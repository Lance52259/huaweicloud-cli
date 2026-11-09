# BatchCreateAgentInvocations

This API is used to create Agent maintenance tasks in batches.

- Service: CES (CES)
- API Version: v3
- Request: `POST /v3/{{project_id}}/agent-invocations/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --invocation_type
    required    string    body    **Definition**
    Task type.
    **Range**
    - **INSTALL**: install
    - **UPDATE**: upgrade
    - **ROLLBACK**: rollback
    - **RETRY**: retry
    - **SET_REMOTE_INSTALLER**: setting the remote installation host
    - **REMOTE_INSTALL**: remote installation
  --instance_ids.[N]
    optional    array<string>    body    **Definition**
    Server ID list. (This parameter is mandatory when the task type is **INSTALL** or **UPDATE**.)
    **Range**
    The array length ranges from 1 to 100.
  --invocation_ids.[N]
    optional    array<string>    body    **Definition**
    Task ID list. This parameter is mandatory when the task type is **ROLLBACK** or **RETRY**.
    **Range**
    The array length ranges from 1 to 100.
  --invocation_target
    optional    string    body    **Definition**
    Task object. The value can only be **telescope**.
    **Range**
    - **telescope**: server monitoring plug-in
  --origin
    optional    string    body    **Definition**
    Source for calling the Agent task APIs.
    **Range**
    - **CES**: Cloud Eye console
    - **APICOM_BMS**: BMS
    - **ADMIN_SERVER**: O&M platform
  --remote_install_meta.[N].instance_name
    optional    string    body    **Definition**
    Name of the server for remotely installing the Agent.
    **Range**
    [1,128]
  --remote_install_meta.[N].password
    optional    string    body    **Definition**
    Password for logging in to the server for remotely installing the Agent.
    **Range**
    [1,3000]
  --remote_install_meta.[N].port
    optional    string    body    **Definition**
    Port for logging in to the server for remotely installing the Agent.
    **Range**
    [1,5]
  --remote_install_meta.[N].remote_ip
    optional    string    body    **Definition**
    IP address of the server for remotely installing the Agent.
    **Range**
    The value allows 1 to 15 characters and can only contain digits and dots (.).
  --remote_install_meta.[N].remote_use_pem
    optional    boolean    body    **Definition**
    Whether a key pair is used to connect to the server for remotely installing the Agent. If the value is **false**, a password is used.
    **Range**
    - **false**: password
    - **true**: key
  --remote_install_meta.[N].user_name
    optional    string    body    **Definition**
    Username for logging in to the server for remotely installing the Agent.
    **Range**
    [1,16]
  --version
    optional    string    body    **Definition**
    Version number.
    **Range**
    [0,64]
  --version_type
    optional    string    body    **Definition**
    Version that the Agent will be upgraded to.
    **Range**
    - **BASIC_VERSION**: basic version
    - **ADVANCE_VERSION**: enhanced version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES BatchCreateAgentInvocations/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchCreateAgentInvocations/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "invocation_ids": [
      {}
    ],
    "invocation_target": "telescope",
    "invocation_type": "INSTALL",
    "origin": "CES",
    "remote_install_meta": [
      {
        "instance_name": "string",
        "password": "string",
        "port": "string",
        "remote_ip": "string",
        "remote_use_pem": true,
        "user_name": "string"
      }
    ],
    "version": "string",
    "version_type": "BASIC_VERSION"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES BatchCreateAgentInvocations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  invocations.[N].instance_id
    string    **Definition**
    Server ID.
    **Range**
    The value allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
  invocations.[N].invocation_id
    string    **Definition**
    Task ID.
    **Range**
    The value allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
  invocations.[N].ret_status
    string    **Definition**
    Task result. The value can be **successful** or **error**.
    **Range**
    - **successful**: succeeded
    - **error**: failed
  invocations.[N].error_code
    string    **Definition**
    Error code.
    **Range**
    The value starts with "invocationmgr." and is followed by four digits.
  invocations.[N].error_msg
    string    **Definition**
    Error message.
    **Range**
    [1,128]
```

## Output Examples

### Successful response example (HTTP 201)

```json
[
  {
    "instance_id": "instancexxx001",
    "ret_status": "successful"
  },
  {
    "error_msg": "do not meet the installation conditions",
    "instance_id": "instancexxx002",
    "ret_status": "error"
  }
]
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

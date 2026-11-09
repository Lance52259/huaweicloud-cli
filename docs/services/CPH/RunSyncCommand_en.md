# RunSyncCommand

This API is only used to synchronously run ADB shell commands and return the command output on a cloud phone. Within one minute, you can call this API for up to 6 times. The timeout interval for a cloud phone to run a command is 2 seconds, and the API calling time does not exceed 30 seconds (excluding the 2-second timeout interval). A larger number of cloud phones indicates a longer API calling time in total.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones/sync-commands`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --command
    required    string    body    Specifies the ADB command. The value is fixed at **shell**.
  --content
    required    string    body    Specifies the command to be executed.
    
    The command can contain a maximum of 1,024 bytes, including only letters, digits, underscores (_), periods (.), slashes (/), colons (:), and hyphens (-).
  --phone_ids.[N]
    optional    array<string>    body    Specifies the ID list of cloud phones.
    This parameter is mandatory when there is no parameter **server_ids**. If there is parameter **server_ids**, set **phone_ids** only.
  --server_ids.[N]
    optional    array<string>    body    Specifies the ID list of cloud phone servers.
    This parameter is mandatory when there is no parameter **phone_ids**. If there is parameter **phone_ids**, set **phone_ids** only.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH RunSyncCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH RunSyncCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command": "string",
    "content": "ls -l /system",
    "phone_ids": [
      {}
    ],
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH RunSyncCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  jobs.[N].phone_id
    string    Unique ID of a cloud phone. This parameter is contained in tasks related to cloud phones.
  jobs.[N].job_id
    string    Specifies the unique ID of a task.
  jobs.[N].status
    integer    Specifies the task status.
    - **2**: successful
    - **1**: running
    - **-1**: failed
  jobs.[N].error_code
    string    Task error code.
  jobs.[N].error_msg
    string    Specifies the error message returned for the task.
  jobs.[N].execute_msg
    string    Specifies the content returned after a task is executed. The value can contain a maximum of 1,024 bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "error_code": "CPS.0191",
      "error_msg": "Run command failed.",
      "execute_msg": "ls: cannot access '/system': No such file or directory",
      "job_id": "3fc17538866a4ff3a014d8bc6aaa4b69",
      "phone_id": "1234567b8bab40ffb711234cb80d0234",
      "status": -1
    },
    {
      "error_code": "",
      "error_msg": "",
      "execute_msg": "xxxxx",
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "phone_id": "1678567b8bab40f93711234cb80d0764",
      "status": 2
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

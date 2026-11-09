# CreateAntiVirusTask

This API is used to create a virus scan task.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/antivirus/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which has been discarded.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --action
    required    string    body    **Definition**
    Action
    **Range**
    - **auto**: automatic handling
    - **manual**: manual handling
  --host_ids.[N]
    required    array<string>    body    Policy management server list
  --scan_type
    required    string    body    **Definition**
    Job type
    **Range**
    Its value can be:
      - **quick**: quick scan
      - **full**: full disk scan
      - **custom**: custom scan
  --task_name
    required    string    body    **Definition**
    Task
    **Range**
    Each tag value can contain a maximum of 255 Unicode characters.
  --task_id
    optional    string    body    Task ID. When a virus scan task is created, task_id is null. When the task is re-executed, task_id is not null and is the ID of the current task.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateAntiVirusTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateAntiVirusTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "auto",
    "host_ids": [
      {}
    ],
    "scan_type": "quick",
    "task_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
    "task_name": "task name"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateAntiVirusTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    Job ID.
    **Range**
    The value can contain 1 to 64 characters.
  policy_id
    string    **Definition**
    Policy ID
    **Range**
    The value can contain 1 to 64 characters.
  result
    boolean    **Definition**
    Indicates whether all operations are successful.
    **Range**
    - **true**: yes
    - **false**: no
  fail_reasons.[N].reason
    string    **Definition**
    Cause
    **Range**
    Length: 1 to 100 characters
  fail_reasons.[N].host_id
    string    **Definition**
    Host ID
    **Range**
    The value can contain 1 to 64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fail_reasons": [
    {
      "host_id": "xxx",
      "reason": "xxx"
    }
  ],
  "policy_id": "xxx",
  "result": true,
  "task_id": "xxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

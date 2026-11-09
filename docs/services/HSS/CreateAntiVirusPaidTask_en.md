# CreateAntiVirusPaidTask

This API is used to create a paid virus scan task.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/antivirus/pay-per-scan/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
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
    required    array<string>    body    Virus scan server list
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
  --file_types.[N]
    optional    array<integer>    body    File type. The options are as follows:
      - 0: all
      - 1: executable
      - 2: compression
      - 3: script
      - 4: document
      - 5: image
      - 6: audio and video
  --ignore_dir
    optional    string    body    Excluded directories. Use semicolons (;) to separate multiple directories.
  --scan_dir
    optional    string    body    Scan directories. Use semicolons (;) to separate multiple directories.
  --task_id
    optional    string    body    Task ID. When a virus scan task is created, task_id is null. When the task is re-executed, task_id is not null and is the ID of the current task.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateAntiVirusPaidTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateAntiVirusPaidTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "auto",
    "file_types": [
      {}
    ],
    "host_ids": [
      {}
    ],
    "ignore_dir": "/root",
    "scan_dir": "/root",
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
hcloud HSS CreateAntiVirusPaidTask --cli-profile=profileName --cli-jsonInput=request.json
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
      "host_id": "037462ba-6e4e-462a-97f5-ed6d61a9cb2e",
      "reason": "Server OS version too early."
    }
  ],
  "policy_id": "00000000-0000-0000-0000-000000000000",
  "result": false,
  "task_id": "00000000-0000-0000-0000-000000000000"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

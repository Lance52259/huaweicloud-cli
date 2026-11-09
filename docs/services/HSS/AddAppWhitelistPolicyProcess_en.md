# AddAppWhitelistPolicyProcess

This API is used to add a process to the process whitelist policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/app/{{policy_id}}/process`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_id
    required    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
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
  --process_info_list.[N].cmdline
    optional    string    body    **Definition**
    Process command line.
    **Constraints**
    N/A
  --process_info_list.[N].container_id
    optional    string    body    **Definition**
    Container ID.
    **Range**
    The value can contain 1 to 128 characters.
  --process_info_list.[N].file_size
    optional    integer    body    **Definition**
    File size.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  --process_info_list.[N].process_hash
    optional    string    body    Process hash
  --process_info_list.[N].process_name
    optional    string    body    **Definition**
    Process name.
    **Range**
    The value can contain 1 to 128 characters.
  --process_info_list.[N].process_path
    optional    string    body    **Definition**
    Process path.
    **Range**
    The value can contain 1 to 256 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS AddAppWhitelistPolicyProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddAppWhitelistPolicyProcess --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "process_info_list": [
      {
        "cmdline": 33271,
        "container_id": "cce6666",
        "file_size": 16155648,
        "process_hash": "string",
        "process_name": "string",
        "process_path": "string"
      }
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS AddAppWhitelistPolicyProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

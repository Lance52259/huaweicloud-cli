# ListAppWhitelistPolicyProcess

This API is used to query the processes identified by the process whitelist policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/app/{{policy_id}}/process`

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
  --enterprise_project_id
    required    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    Length: 1 to 256 characters
    **Default Value**
    **0**: default enterprise project.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --file_signer
    optional    string    query    **Definition**
    File signature.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --handle_status
    optional    string    query    **Definition**
    Confirmation status.
    **Constraints**
    N/A
    **Range**
    - **confirmed**
    - **unconfirmed**
    
    **Default Value**
    N/A
  --os_type
    optional    string    query    **Definition**
    OS type.
    **Constraints**
    N/A
    **Range**
    - **Linux**
    - **Windows**
    
    **Default Value**
    None
  --process_hash
    optional    string    query    **Definition**
    Process hash.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --process_name
    optional    string    query    **Definition**
    Process name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --process_path
    optional    string    query    **Definition**
    Process path.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --process_status
    optional    string    query    **Definition**
    Trust status.
    **Constraints**
    N/A
    **Range**
    - **trust**
    - **suspicious**
    - **malicious**
    - **unknown**
    
    **Default Value**
    N/A
  --process_type
    optional    string    query    **Definition**
    Process type.
    **Constraints**
    N/A
    **Range**
    - **system**: system program
    - **interpretive**: interpretive program
    - **normal**: common executable program
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAppWhitelistPolicyProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAppWhitelistPolicyProcess --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_signer": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "process_hash": "value",
    "process_name": "value",
    "process_path": "value",
    "process_status": "value",
    "process_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAppWhitelistPolicyProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].process_name
    string    **Definition**
    Process name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].process_path
    string    **Definition**
    Process path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_hash
    string    Process hash
  data_list.[N].handle_status
    string    **Definition**
    Handling method.
    **Range**
    - **confirmed**
    - **unconfirmed**
  data_list.[N].specified_path
    string    **Definition**
    Specified directory.
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].cmdline
    string    **Definition**
    Process command line.
    **Constraints**
    N/A
  data_list.[N].file_size
    integer    **Definition**
    File size.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  data_list.[N].file_signer
    string    **Definition**
    File signature.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].process_type
    integer    **Definition**
    Process type.
    **Constraints**
    N/A
    **Range**
    - *1**: system program
    - **2**: interpretive program
    - **3**: common executable program
  data_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].app_type
    string    **Definition**
    Application type.
    **Constraints**
    N/A
  data_list.[N].whitelist_count
    integer    **Definition**
    Whitelist confirmation count
    **Constraints**
    N/A
  data_list.[N].blacklist_count
    integer    **Definition**
    Blacklist confirmation count
    **Constraints**
    N/A
  data_list.[N].trust_status_source
    integer    **Definition**
    Process trust status.
    **Constraints**
    N/A
    **Range**
    - **0**: intelligence
    - **1**: malware
    - **2**: manual confirmation
    - **3**: self-learning
    
    **Default Value**
    N/A
  data_list.[N].process_status
    string    **Definition**
    Process trust status.
    **Constraints**
    N/A
    **Range**
    - **trust**
    - **suspicious**
    - **malicious**
    - **unknown**
    
    **Default Value**
    N/A
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_type": "",
      "blacklist_count": 2147483647,
      "cmdline": "",
      "file_signer": "222",
      "file_size": 2147483647,
      "handle_status": "confirmed",
      "os_type": "Linux",
      "process_hash": "",
      "process_name": "ssh",
      "process_path": "/bin/ssh",
      "process_status": "trust",
      "process_type": 1,
      "specified_path": "ssh",
      "trust_status_source": 1,
      "whitelist_count": 2147483647
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

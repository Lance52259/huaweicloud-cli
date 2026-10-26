# ListIacFileRisks

This API is used to obtain the risk list of the IAC file.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/iac/file/risks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_id
    required    string    query    **Definition**
    File ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    
    **Default Value**
    N/A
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
  --risk_category
    optional    string    query    **Definition**
    Risk category
    **Constraints**
    N/A
    **Range**
    Kubernetes YAML risk classification. The options are as follows:
      - control_plane: control plane
      - access_control
      - network
      - workload
      - secrets: Key management
      - node_escape
    
    **Default Value**
    N/A
  --risk_level
    optional    string    query    **Definition**
    Risk level
    **Constraints**
    N/A
    **Range**
    - high
    - medium
    - low
    - tips
    
    **Default Value**
    N/A
  --risk_name
    optional    string    query    Risk name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListIacFileRisks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListIacFileRisks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_id": "value",
    "limit": 1,
    "offset": 1,
    "risk_category": "value",
    "risk_level": "value",
    "risk_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListIacFileRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of IAC file risks
  data_list.[N].risk_id
    string    Risk ID
  data_list.[N].rule_id
    string    Risk detection rule ID
  data_list.[N].risk_name
    string    Risk name
  data_list.[N].risk_level
    string    Risk level. The options are as follows:
      - high
      - medium
      - low
      - tips
  data_list.[N].risk_category
    string    Risk types, which are as follows:
      - control_plane: control plane
      - access_control
      - network
      - workload
      - secrets: key management
      - node_escape
  data_list.[N].risk_num
    integer    Risks
  data_list.[N].last_scan_time
    integer    Last Scanned
  data_list.[N].description
    string    Risk Description
  data_list.[N].remediation
    string    Risk Handling Suggestion
  data_list.[N].build_instruction
    string    Commands with risks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "build_instruction": "some build instruction",
      "description": "some risk description.",
      "last_scan_time": 1745311451000,
      "remediation": "some risk remediation.",
      "risk_category": "access_control",
      "risk_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
      "risk_level": "high",
      "risk_name": "RBAC enabled",
      "risk_num": 7,
      "rule_id": "C-0035"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

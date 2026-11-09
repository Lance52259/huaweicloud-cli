# ExportRisks

This API is used to export cluster environment security information.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/cluster/risk/export-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --export_size
    required    integer    query    **Definition**
    Number of exported data records.
    **Constraints**
    N/A
    **Range**
    N/A
    
    **Default Value**
    N/A
  --risk_type
    required    string    query    **Definition**
    Risk type.
    **Constraints**
    N/A
    **Range**
    - **iac_risk: IaC risk
    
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
  --export_headers.[N].[N]
    required    array<string>    body    **Definition**
    Key of the table header information or table header name.
    **Range**
    Length: 1 to 256 characters
  --iac_items.file_id_list.[N]
    optional    array<string>    body    **Definition**
    File ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --iac_items.file_name
    optional    string    body    **Definition**
    File name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --iac_items.file_type
    optional    string    body    **Definition**
    File type
    **Constraints**
    N/A
    **Range**
    - **dockerfile**: Dockerfile file.
    - **k8s_yaml**: Kubernetes YAML file.
    **Default Value**
    N/A
  --iac_items.risky
    optional    boolean    body    **Definition**
    Risky or not.
    **Constraints**
    N/A
    **Range**
    - **true**: There is a risk.
    - **false**: There is no risk.
    **Default Value**
    N/A
  --iac_items.scan_type
    optional    string    body    **Definition**
    Scan Mode
    **Constraints**
    N/A
    **Range**
    
    - **manual_scan**: manual scan.
    - **cicd_scan**: CI/CD scan.
    **Default Value**
    manual_scan
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportRisks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportRisks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "export_headers": [
      {}
    ],
    "iac_items": {
      "file_id_list": [
        {}
      ],
      "file_name": "string",
      "file_type": "string",
      "risky": true,
      "scan_type": "string"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1,
    "risk_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ExportRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    Task ID
    **Range**
    Length: 1 to 64 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "b02cdc6b-aeed-4232-911f-3e4e2a2d991a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

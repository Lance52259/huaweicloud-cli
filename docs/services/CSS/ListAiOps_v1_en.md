# ListAiOps

CSS provides intelligent O&M functions to detect potential risks in clusters. After the detection task is complete, you can view details about the risk items of the cluster and handle the risks in a timely manner based on the risk suggestions. This interface is used to obtain the intelligent O&M task list and details.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Explanation**：
    Specifies the ID of the cluster on which the operation is performed. For details, see [Obtaining the Cluster ID] (css_03_0101.xml).
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    Specifies the cluster ID.
    **Default value**：
    Not involved
  --limit
    optional    integer    query    **Parameter Explanation**：
    Indicates the maximum number of pages in the list. The default value is 10, that is, 10 tasks can be queried at a time.
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    1-1000
    **Default value**：
    10
  --offset
    optional    integer    query    **Parameter Explanation**：
    Indicates the offset, which indicates that the query starts from the count following the offset.
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    0-1000
    **Default value**：
    0
  --report
    optional    string    query    **Parameter Explanation**：
    Obtain the latest report or historical report.
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    - current   Only the latest detection report is obtained.
    - history   Obtains only the current historical detection report.
    **Default value**：
    Not involved
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS ListAiOps/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS ListAiOps/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "report": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS ListAiOps/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  aiops_list.[N].id
    string    **Parameter Explanation**：
    Specifies the ID of a cluster risk detection task.
    **Range of values**：
    Not involved
  aiops_list.[N].check_type
    string    **Parameter Explanation**：
    Detection range
    **Range of values**：
    - full_detection: full detection
    - unavailability_detection: cluster unavailability detection
    - partial_detection: partial detection
  aiops_list.[N].trigger_type
    string    **Parameter Explanation**:
    Trigger Type
    **Range of values**:
    - manual: manual
    - auto: automatic
  aiops_list.[N].name
    string    **Parameter Explanation**：
    Specifies the name of a cluster risk detection task.
    **Range of values**：
    Not involved
  aiops_list.[N].desc
    string    **Parameter Explanation**：
    Description of a cluster risk detection task.
    **Range of values**：
    Not involved
  aiops_list.[N].status
    integer    **Parameter Explanation**：
    Task execution status.
    **Range of values**：
    - 150: disabled.
    - 200: enabled.
    - 300: sent.
  aiops_list.[N].create_time
    integer    **Parameter Explanation**：
    Time when a cluster risk detection task is created.
    **Range of values**：
    Format: Unix timestamp.
  aiops_list.[N].summary.highRisk
    integer    **Parameter Explanation**：
    Cluster risk overview.
    **Range of values**：
    Not involved
  aiops_list.[N].summary.mediumRisk
    integer    **Parameter Explanation**：
    Indicates the number of cluster risk detection items that are determined as medium risks.
    **Range of values**：
    0-100
  aiops_list.[N].summary.normal
    integer    **Parameter Explanation：
    Number of normal cluster risk check items.
    **Range of values**：
    0-100
  aiops_list.[N].summary.suggestion
    integer    **Parameter Explanation**：
    Indicates the number of cluster risk detection items that are identified as warning items.
    **Range of values**：
    0-100
  aiops_list.[N].task_risks.[N].id
    string    **Parameter Explanation**：
    Detection Item ID
    **Range of values**：
    Not involved
  aiops_list.[N].task_risks.[N].name
    string    **Parameter Explanation**：
    Detection Item Name
    **Range of values**：
    Not involved
  aiops_list.[N].task_risks.[N].desc
    string    **Parameter Explanation**：
    Test Item Description
    **Range of values**：
    Not involved
  aiops_list.[N].task_risks.[N].level
    string    **Parameter Explanation**：
    Test Result Risk Level
    **Range of values**：
    Not involved
  aiops_list.[N].task_risks.[N].result
    string    **Parameter Explanation**：
    Test result
    **Range of values**：
    Not involved
  aiops_list.[N].task_risks.[N].suggestion
    string    **Parameter Explanation**：
    Test Suggestions
    **Range of values**：
    Not involved
  total_size
    integer    Total number of cluster smart checkup tasks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "check_type": "full_detection",
    "create_time": 1763365380723,
    "id": "0f896cea-c56a-4235-8cf2-69018229c903",
    "name": "aiops-1763365380724",
    "status": 200,
    "summary": {
      "highRisk": 0,
      "mediumRisk": 0,
      "normal": 1,
      "suggestion": 0
    },
    "task_risks": [
      {
        "desc": "desc",
        "id": "nodeDiskCheck",
        "level": "normal",
        "name": "name",
        "result": "result",
        "suggestion": "suggestion"
      }
    ],
    "trigger_type": "manual"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

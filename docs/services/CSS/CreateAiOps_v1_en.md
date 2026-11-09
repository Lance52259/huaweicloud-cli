# CreateAiOps

This interface is used to create a cluster detection task.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops`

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
  --alarm.level
    optional    string    body    **Constraints and limitations**：
    Report sending risk type. This function is obsolete.
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    Not involved
    **Default value**：
    Not involved
  --alarm.smn_topic
    optional    string    body    **Constraints and limitations**：
    Report sending topic. This function is discarded.
    **Constraints and limitations**：
    Not involved
    **Default value**：
    Not involved
  --check_items.[N]
    optional    array<string>    body    **Parameter Description**：
    Select some of the check items from the Full check item list. This parameter is valid only when check_type is set to partial_detection.
    **Constraints and limitations**：
    Not involved
    **Value Range**：
    Not involved
    **Default Value**：
    Not involved
  --check_type
    optional    string    body    **Parameter Description**：
    Select some of the check items from the All check items list and enter the check item list.
    **Constraints and limitations**：
    This parameter is valid only when check_type is set to partial_detection.
    **Value Range**：
    Obtain the latest supported detection items from ShowAiOpsDetector and enter the ID string list of the detection items.
    **Default Value**：
    Not involved
  --description
    optional    string    body    **Parameter Description**：
    Detection report description, which can be customized.
    **Constraints and limitations**：
    Not involved
    **Value Range**：
    0 to 255 characters
    **Default Value**：
    Not involved
  --name
    optional    string    body    **Parameter Description**：
    Indicates the detection report name. You can customize the detection name.
    **Constraints and limitations**：
    Not involved
    **Value Range**：
    The value is a string of 4 to 64 characters, including only digits, letters, hyphens (-), and underscores (_), and must start with a letter.
    **Default Value**：
    Not involved
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS CreateAiOps/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateAiOps/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm": {
      "level": "ES-Test-new",
      "smn_topic": "ES-Test-new"
    },
    "check_items": [
      {}
    ],
    "check_type": "ES-Test-new",
    "description": "string",
    "name": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS CreateAiOps/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

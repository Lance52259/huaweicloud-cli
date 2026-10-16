# CreateAiOps

This interface is used to create a cluster detection task.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CSS CreateAiOps/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateAiOps/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alarm": {
      "level": "value",
      "smn_topic": "value"
    },
    "check_items": [
      {}
    ],
    "check_type": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateAiOps/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

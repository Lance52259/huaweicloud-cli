# ShowWorkflowLabels

The List Workflow Labels API is used to query the label information of all workflows in a specified project.
This API is applicable when users need to view the label configuration of all workflows in a project for resource management and filtering. Before calling this API, users must be logged in and have permission to view workflow labels. The response body contains the labels of workflows, including label keys and values. If the user does not have the required permission or no workflows exist in the project, the API returns the corresponding error information or an empty list.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/labels`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned data entries.
  --offset
    optional    integer    query    Offset of a data entry.
  --order
    optional    string    query    instance order
  --sort_by
    optional    string    query    Sorting field. Options: 
    - **user_name**: IAM user
    - **create_time**: created at
  --template_id
    optional    string    query    **Description**: Workflow template ID.
    **Constraints**: None.
    **Value range**: N/A.
    **Default value**: N/A.
```

## Examples

1. Run `hcloud ModelArts ShowWorkflowLabels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowWorkflowLabels --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "template_id": "value"
  }
}
```

```bash
hcloud ModelArts ShowWorkflowLabels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<string>    **Description**: Array of labels.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "label",
  "label2"
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

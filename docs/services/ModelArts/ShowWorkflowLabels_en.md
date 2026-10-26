# ShowWorkflowLabels

The List Workflow Labels API is used to query the label information of all workflows in a specified project.
This API is applicable when users need to view the label configuration of all workflows in a project for resource management and filtering. Before calling this API, users must be logged in and have permission to view workflow labels. The response body contains the labels of workflows, including label keys and values. If the user does not have the required permission or no workflows exist in the project, the API returns the corresponding error information or an empty list.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/labels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowWorkflowLabels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowWorkflowLabels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowWorkflowLabels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

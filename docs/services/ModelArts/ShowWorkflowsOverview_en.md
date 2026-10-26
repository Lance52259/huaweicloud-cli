# ShowWorkflowsOverview

This interface is used to obtain workflow statistics.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/overview`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    Workflow description.
  --name
    optional    string    query    Workflow name The value is a string of 1 to 64 characters, starting with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --search_type
    optional    string    query    Filtering mode. The options are as follows:
    - **equal**: exact match
    - **contain** fuzzy match
    
    The filtering fields are defined by each API. For example, if a workflow supports filtering by name, the filtering field is **name**. **name=workflow&search_type=contain** indicates that all workflows whose names contain **Workflow** are returned.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowWorkflowsOverview --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowWorkflowsOverview --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "name": "value",
    "search_type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowWorkflowsOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  stat.{*}
    integer    Status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "stat": {
    "abnormal": 0,
    "completed": 1,
    "init": 0,
    "never_executed": 0,
    "running": 0,
    "stopped": 0
  },
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

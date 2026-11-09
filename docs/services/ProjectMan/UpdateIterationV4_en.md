# UpdateIterationV4

Update Scrum Project Iteration

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/iterations/{{iteration_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --iteration_id
    required    integer    path    Identifies a sprint.
  --begin_time
    required    string    body    Start time, in the format of year-month-day.
  --end_time
    required    string    body    End time, in the format of year-month-day.
  --name
    required    string    body    Title
  --description
    optional    string    body    Description
  --over_type
    optional    string    body    When the iteration ends, all work items are closed, and work items that are not closed are placed in the block. When the value of status is updated to 2, over_type needs to be set.
  --status
    optional    string    body    Iteration status. The options are as follows: 0: not started <--> 1: in progress <--> 2: ended <--> 1<--> 0. The status cannot be changed across states.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan UpdateIterationV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan UpdateIterationV4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "begin_time": "2020-07-12",
    "description": "Combining Regions",
    "end_time": "2020-07-19",
    "name": "Iteration 1",
    "over_type": "close",
    "status": "2"
  },
  "path": {
    "iteration_id": 1,
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan UpdateIterationV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

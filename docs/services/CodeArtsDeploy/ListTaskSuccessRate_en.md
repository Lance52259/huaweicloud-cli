# ListTaskSuccessRate

Obtains the application deployment success rate of a specified application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v2/{{project_id}}/tasks/metrics/success-rate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_date
    required    string    body    Specifies the right boundary (included) of the execution start time range, in the format of yyyy-MM-dd. The maximum time range is one year.
  --start_date
    required    string    body    Specifies the left boundary (included) of the execution start time range, in the format of yyyy-MM-dd.
  --task_ids.[N]
    required    array<string>    body    Task ID list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListTaskSuccessRate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListTaskSuccessRate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_date": "2022-02-03",
    "start_date": "2022-02-02",
    "task_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListTaskSuccessRate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID.
  project_name
    string    Project Name
  start_date
    string    Specifies the left boundary (included) of the execution start time range, in the format of yyyy-MM-dd.
  end_date
    string    Specifies the right boundary (included) of the execution start time range, in the format of yyyy-MM-dd. The maximum time range is one year.
  tasks_success_rate.[N].task_id
    string    Specifies the task ID.
  tasks_success_rate.[N].task_name
    string    Application name.
  tasks_success_rate.[N].success_rate
    string    Success rate.
  tasks_success_rate.[N].record_count
    integer    Number of deployment records.
  tasks_success_rate.[N].success_record_count
    integer    Number of successful deployment records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_date": "2022-10-26",
  "project_id": "89931e210b214b5892ea833712f0f5e0",
  "project_name": "Happy",
  "start_date": "2022-01-01",
  "tasks_success_rate": [
    {
      "record_count": 8,
      "success_rate": "0",
      "success_record_count": 0,
      "task_id": "5bf0a54f36b04ddda7b94470fee39307",
      "task_name": "happy482-Tests-URL-Health"
    },
    {
      "record_count": 14,
      "success_rate": "14.29",
      "success_record_count": 2,
      "task_id": "b6d20b703ffe4a04bc68790ddabf6ab7",
      "task_name": "happy486-Starts_Stops-Tomcat"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

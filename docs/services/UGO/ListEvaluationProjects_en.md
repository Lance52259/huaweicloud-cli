# ListEvaluationProjects

This API is used to query evaluation projects.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/evaluation-projects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --evaluation_project_name
    optional    string    query    Evaluation project name (fuzzy search).
  --evaluation_project_status
    optional    string    query    Evaluation project status.
  --limit
    optional    integer    query    Number of items displayed per page.
  --offset
    optional    integer    query    Offset of the pagination query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UGO ListEvaluationProjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UGO ListEvaluationProjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "evaluation_project_name": "value",
    "evaluation_project_status": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UGO ListEvaluationProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of evaluation projects.
  evaluation_projects.[N].evaluation_project_id
    integer    Evaluation project ID.
  evaluation_projects.[N].evaluation_project_name
    string    Evaluation project name.
  evaluation_projects.[N].evaluation_project_status
    string    Evaluation project status.
  evaluation_projects.[N].project_status_detail.object_collection_status
    string    Collection status.
  evaluation_projects.[N].project_status_detail.object_collection_progress
    string    Collection progress.
  evaluation_projects.[N].project_status_detail.pre_migration_status
    string    Evaluation status.
  evaluation_projects.[N].project_status_detail.pre_migration_progress
    string    Evaluation progress.
  evaluation_projects.[N].source_db_type
    string    Source database type.
  evaluation_projects.[N].source_db_version
    string    Source database version.
  evaluation_projects.[N].target_db_type
    string    Target database type.
  evaluation_projects.[N].target_db_version
    string    Target database version.
  evaluation_projects.[N].collect_size
    integer    Size of collected SQL statements, in bytes.
  evaluation_projects.[N].resource_id
    string    Resource ID.
  evaluation_projects.[N].created_time
    string    Creation time.
  evaluation_projects.[N].updated_time
    string    Update time.
  evaluation_projects.[N].error_reason
    string    Failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "evaluation_projects": [
    {
      "collect_size": 4623291,
      "created_time": "2022-06-23T03:34:39Z",
      "error_reason": "",
      "evaluation_project_id": 187,
      "evaluation_project_name": "ugo_best",
      "evaluation_project_status": "PENDING",
      "project_status_detail": {
        "object_collection_status": "COMPLETED",
        "pre_migration_status": "COMPLETED"
      },
      "resource_id": "826c916c-421d-4d9f-a68c-38bc3a9504ad",
      "source_db_type": "ORACLE",
      "source_db_version": "11g",
      "target_db_version": "",
      "updated_time": "2022-06-23T03:34:39Z"
    },
    {
      "collect_size": 2914875,
      "created_time": "2022-06-21T06:58:18Z",
      "error_reason": "",
      "evaluation_project_id": 129,
      "evaluation_project_name": "ugo1_best",
      "evaluation_project_status": "PENDING",
      "project_status_detail": {
        "object_collection_status": "COMPLETED",
        "pre_migration_status": "COMPLETED"
      },
      "resource_id": "c98da3c4-7afb-4b62-85f3-c8cb5f2393ef",
      "source_db_type": "ORACLE",
      "source_db_version": "11g",
      "target_db_version": "",
      "updated_time": "2022-06-21T06:58:18Z"
    }
  ],
  "total_count": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListResourceJobs

This API is used to query the information about jobs of a specified resource. **COMPLETED** indicates that the job has been successfully completed. **RUNNING** indicates that the job is being executed. **FAILED** indicates that the job fails to be executed.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/resources/{{resource_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    - **Definition**: Unique ID of the enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --limit
    optional    integer    query    - **Definition**: Number of records returned on each page.
    - **Constraints**: **limit** must be used together with **marker**. For details, see the description of **marker**.
    - **Value range**: 0 to 2^31 – 1
    - **Default value**: 2000
  --marker
    optional    string    query    - **Definition**: A resource ID for pagination query, indicating that the query starts from the next record of the specified resource ID.
    - **Constraints**: **marker** must be used together with **limit**.
        - If parameters **marker** and **limit** are not specified, all resource records on the first page will be returned.
        - If **marker** is not specified and **limit** is set to **10**, the first 10 resource records will be returned.
        - If **marker** is set to the resource ID of the tenth record and **limit** is set to **10**, the 11th to 20th resource records will be returned.
        - If **marker** is set to the resource ID of the tenth record and **limit** is not specified, the 11th to 2000th resource records will be returned (the default value of **limit** is **2000**).
    - **Range**: N/A
    - **Default value**: N/A
```

## Examples

```bash
hcloud ESW ListResourceJobs --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].id
    string    - **Definition**: Unique job ID.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].name
    string    - **Definition**: Name of the current job.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].status
    string    - **Definition**: Job status.
    - **Constraints**: N/A
    - **Range**:
        - **RUNNING**
        - **FAILED**
        - **COMPLETED**
    - **Default value**: N/A
  jobs.[N].begin_time
    string    - **Definition**: Time when the job was started.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].end_time
    string    - **Definition**: Time when the job was completed.
    - **Constraints**:
        - The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
        - This parameter is displayed only when the job status is **FAILED** or **COMPLETED**.
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].process
    string    - **Definition**: Current job progress, displayed as a percentage.
    - **Constraints**: This parameter is displayed only when the job status is **RUNNING**.
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].fail_reason
    string    - **Definition**: The reason why the job fails.
    - **Constraints**: This parameter is displayed only when the job status is **FAILED**.
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].resource_id
    string    - **Definition**: ID of the resource associated with the job.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].resource_name
    string    - **Definition**: Name of the resource associated with the job.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  jobs.[N].resource_type
    string    - **Definition**: Type of the resource associated with the job.
    - **Constraints**: N/A
    - **Range**:
        - **instance**: enterprise switch
    - **Default value**: N/A
  jobs.[N].project_id
    string    - **Definition**: ID of the project to which the enterprise switch belongs.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  page_info.next_marker
    string    - **Definition**: The last record on the current page. The parameter **next_marker** does not exist on the last page.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  page_info.previous_marker
    string    - **Definition**: ID of the resource from which the pagination query starts. If the parameter is left blank, only resources on the first page are queried.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  page_info.current_count
    integer    - **Definition**: Total number of records on the current page.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  request_id
    string    - **Definition**: Unique request ID.
    - **Constraints**: The value is in the UUID format.
    - **Range**: N/A
    - **Default value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "begin_time": "2025-10-22T03:25:41",
      "end_time": "2025-10-22T03:25:43",
      "id": "25578d6b-7394-48fd-b647-3308c476cb6d",
      "name": "DeleteHAInstance",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "resource_id": "3bbe7af1-1355-4e41-9fee-721bd80de2ab",
      "resource_name": "esw-fee1",
      "resource_type": "instance",
      "status": "COMPLETED"
    },
    {
      "begin_time": "2025-10-22T03:23:13",
      "end_time": "2025-10-22T03:25:01",
      "fail_reason": "WaitCreateServerJobTask Failed",
      "id": "71c1c3fc-c2ab-4d78-8964-b38b270dcde8",
      "name": "CreateHAInstance",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "resource_id": "3bbe7af1-1355-4e41-9fee-721bd80de2ab",
      "resource_name": "esw-fee1",
      "resource_type": "instance",
      "status": "FAILED"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "25578d6b-7394-48fd-b647-3308c476cb6d"
  },
  "request_id": "f8ef8704d8eb6a13988a01f4e37307fc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

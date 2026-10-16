# ListFactoryWorkspacesApproval

This API is used to query the application list in Review Center.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/workspaces/approval`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --apply_id
    optional    string    query    Application number.
  --approver_name
    optional    string    query    Approver.
  --begin_time
    optional    integer    query    Application start time, 13 digit timestamp.
  --create_user
    optional    string    query    Applicant, this parameter is only supported for use on pending and approved pages.
  --end_time
    optional    integer    query    Application end time, 13 digit timestamp. When the start and end times are not transmitted, the data from the previous 7 days to the current day is queried by default.
  --limit
    optional    integer    query    Page return results, specifying the maximum number of records per page, ranging from 1 to 100. Example: limit=10
    Default value: 10.
  --object_name
    optional    string    query    object name.
  --object_type
    optional    string    query    Approval Target:
    - JOB: job
    - SCRIPT: script
    
    Default approval for all objects.
  --offset
    optional    integer    query    The starting page of pagination, with a value range greater than or equal to 0. Example: offset=0
    Default value: 0.
  --status
    optional    string    query    status: 
    - DEVELOPING: DEVELOPING 
    - APPROVED: APPROVED 
    - REJECT: REJECT
    
    Default query for all statuses
  --type
    optional    string    query    type: 
    - DEVELOPING: Query pending approval information.
    - FINISHED: Query approved information.
    - APPLY: Query my application page.
    
    Default value:APPLY
```

## Examples

1. Run `hcloud DataArtsStudio ListFactoryWorkspacesApproval --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryWorkspacesApproval --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "apply_id": "value",
    "approver_name": "value",
    "begin_time": 1,
    "create_user": "value",
    "end_time": 1,
    "limit": 1,
    "object_name": "value",
    "object_type": "value",
    "offset": 1,
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryWorkspacesApproval --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_apply_search_list.[N].actual_approver
    string    Current approver.
  job_apply_search_list.[N].apply_id
    string    Approval form ID.
  job_apply_search_list.[N].approval_msg
    string    Approval information.
  job_apply_search_list.[N].approval_time
    integer    Approval time.
  job_apply_search_list.[N].approver_name
    string    Approver.
  job_apply_search_list.[N].change_type
    string    Type of homework or script change: modify or delete.
  job_apply_search_list.[N].create_user
    string    create user
  job_apply_search_list.[N].object_id
    string    Approval object ID.
  job_apply_search_list.[N].object_name
    string    Name of job or script.
  job_apply_search_list.[N].object_type
    string    Approval object type: job or script.
  job_apply_search_list.[N].status
    string    Approval status.
  job_apply_search_list.[N].submit_time
    integer    Approval submission time.
  total
    integer    Total number of approvals.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_apply_search_list": [
    {
      "actual_approver": "ei_dlf_l00341563",
      "apply_id": "1453353598867083264",
      "approval_msg": "ok",
      "approval_time": 1766548111000,
      "approver_name": "ei_dlf_l00341563",
      "change_type": "MODIFY",
      "create_user": "ei_dlf_l00341563",
      "object_id": "935353",
      "object_name": "job_6204",
      "object_type": "JOB",
      "status": "APPROVED",
      "submit_time": 1766548100000
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.5013",
  "error_msg": "The request param is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

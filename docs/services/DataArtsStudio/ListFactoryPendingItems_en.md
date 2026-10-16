# ListFactoryPendingItems

This API is used to query the list of packages to be released.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/pending-items`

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
  --end_time
    optional    string    query    end time.
  --item_name
    optional    string    query    task name.
  --limit
    optional    integer    query    Page return results, specifying the maximum number of records per page. The range is 1 to 100.
    Default value: 10.
  --offset
    optional    integer    query    The number of pages in the pagination list is set to 0 by default. The value range is greater than or equal to 0.
  --start_time
    optional    string    query    start time.
  --submit_user_name
    optional    string    query    submit user name.
  --task_type
    optional    string    query    task type.
  --update_type
    optional    string    query    update type.
```

## Examples

1. Run `hcloud DataArtsStudio ListFactoryPendingItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryPendingItems --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "item_name": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "submit_user_name": "value",
    "task_type": "value",
    "update_type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryPendingItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].deployed_version
    integer    Node version has been released.
  data.[N].item_name
    string    task name.
  data.[N].package_flag
    integer    Packaging status, 0 indicates unpacked.
  data.[N].pending_item_id
    string    Package ID to be released.
  data.[N].pending_version
    integer    Package version to be released.
  data.[N].project_id
    string    Tenant ID + Workspace ID.
  data.[N].submit_timestamp
    integer    submit timestamp.
  data.[N].submit_user_id
    string    submit user id.
  data.[N].submit_user_name
    string    submit user name.
  data.[N].task_id
    string    task id.
  data.[N].task_type
    integer    Task type, with values of 1 and 2.
    1: job
    2: script
  data.[N].update_type
    integer    Change type, with values of 1, 2, and 3.
    1: New addition
    2: Change
    3: Delete
  total
    integer    Number of packages to be released.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "deployed_version": 0,
      "item_name": "job_0242",
      "package_flag": 0,
      "pending_item_id": "4",
      "pending_version": 1,
      "project_id": "62099355b894428e8916573ae635f1f9-workspace-e265f808151d458bb7967e0aaf42d146",
      "submit_timestamp": 1747106103570,
      "submit_user_id": "f8ccc2ff3c7748e8a7bfede38ae1cffa",
      "submit_user_name": "fengqijie",
      "task_id": "451",
      "task_type": 1,
      "update_type": 1
    },
    {
      "deployed_version": 0,
      "item_name": "job_0994",
      "package_flag": 0,
      "pending_item_id": "3",
      "pending_version": 1,
      "project_id": "62099355b894428e8916573ae635f1f9-workspace-e265f808151d458bb7967e0aaf42d146",
      "submit_timestamp": 1747106092403,
      "submit_user_id": "f8ccc2ff3c7748e8a7bfede38ae1cffa",
      "submit_user_name": "fengqijie",
      "task_id": "450",
      "task_type": 1,
      "update_type": 1
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

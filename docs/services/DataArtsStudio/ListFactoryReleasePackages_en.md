# ListFactoryReleasePackages

This API is used to list release packages.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/release-packages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    Workspace ID
  --apply_begin_time
    optional    integer    body    Application start time, 13 digit timestamp
  --apply_end_time
    optional    integer    body    Application end time, 13 digit timestamp
  --apply_user_name
    optional    string    body    Applicant Name
  --apply_user_name_filter.[N]
    optional    array<string>    body    The set of applicant names, filtered based on this field, must be included in the set if application_user name is selected
  --deploy_begin_time
    optional    integer    body    Release start time, 13 digit timestamp
  --deploy_end_time
    optional    integer    body    Release end time, 13 digit timestamp
  --deploy_status_filter.[N]
    optional    array<integer>    body    Publishing Status Collection, 1 is Pending Approval, 2 is Successful, 3 is Failed, 5 is In Progress
  --deploy_user_name
    optional    string    body    Name of publisher
  --deploy_user_name_filter.[N]
    optional    array<string>    body    A collection of publisher names, filtered based on this field. If apply_user name is selected, the name must be included in the collection
  --key_word
    optional    string    body    Package name keyword
  --limit
    optional    integer    body    Paging returns results, default to 10
  --offset
    optional    integer    body    The starting page for pagination, with a default value of 0 and a range of values greater than or equal to 0
  --order_column
    optional    string    body    Sorting field, default to apply_timestamp
  --sorted_direction
    optional    string    body    Sort direction, default to desc
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListFactoryReleasePackages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryReleasePackages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apply_begin_time": 1699113600999,
    "apply_end_time": 1700323199999,
    "apply_user_name": "",
    "apply_user_name_filter": [
      {}
    ],
    "deploy_begin_time": 1699113600999,
    "deploy_end_time": 1699113600999,
    "deploy_status_filter": [
      {}
    ],
    "deploy_user_name": "",
    "deploy_user_name_filter": [
      {}
    ],
    "key_word": "",
    "limit": 10,
    "offset": 0,
    "order_column": "apply_timestamp",
    "sorted_direction": "desc"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListFactoryReleasePackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].apply_timestamp
    integer    Application time, 13 digit timestamp
  data.[N].apply_user_id
    string    Applicant ID
  data.[N].apply_user_name
    string    Applicant Name
  data.[N].delete_flag
    integer    Delete identification, 0 is not deleted, 1 is deleted
  data.[N].deploy_status
    integer    Release status, 1 is pending approval, 2 is successful, 3 is failed, 5 is in progress
  data.[N].deploy_timestamp
    integer    Release time, 13 digit timestamp
  data.[N].deploy_user_id
    string    Publisher ID
  data.[N].deploy_user_name
    string    Name of publisher
  data.[N].package_approvers.[N].user_id
    string    Package approver ID
  data.[N].package_approvers.[N].user_name
    string    Name of approver for publishing package
  data.[N].package_id
    string    Publisher ID
  data.[N].package_name
    string    Name of publisher
  data.[N].project_id
    string    Project ID and spatial information are concatenated using Project ID workspace spatial ID.
  data.[N].workspace_id
    string    The ID of the space where the package is published
  total
    integer    Number of published packages
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "string"
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

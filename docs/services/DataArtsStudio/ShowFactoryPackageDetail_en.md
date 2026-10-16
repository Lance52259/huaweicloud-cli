# ShowFactoryPackageDetail

This API is used to query details about a release package.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/release-packages/{{package_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    Workspace ID
  --package_id
    required    string    path    Publish Package ID
```

## Examples

```bash
hcloud DataArtsStudio ShowFactoryPackageDetail --cli-profile=profileName --project_id=value --package_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  release_package.apply_timestamp
    integer    Application time, 13 digit timestamp
  release_package.apply_user_id
    string    Application ID
  release_package.apply_user_name
    string    Applicant Name
  release_package.delete_flag
    integer    Delete identification, 0 is not deleted, 1 is deleted
  release_package.deploy_status
    integer    Release status, 1 is pending approval, 2 is successful, 3 is failed, 5 is in progress
  release_package.deploy_timestamp
    integer    Release time, 13 digit timestamp
  release_package.deploy_user_id
    string    Publisher ID
  release_package.deploy_user_name
    string    Name of publisher
  release_package.package_approvers.[N].user_id
    string    Package approver ID
  release_package.package_approvers.[N].user_name
    string    Package approver ID
  release_package.package_id
    string    package id
  release_package.package_name
    string    Publishing Package Name
  release_package.project_id
    string    projectID+workspace+workspaceId
  release_package.workspace_id
    string    Workplace ID
  task_details.[N].deploy_status
    integer    Release status, 1 is pending approval, 2 is successful, 3 is failed, 5 is in progress.
  task_details.[N].deployed_version
    integer    Published node version
  task_details.[N].item_name
    string    Publish Task Name
  task_details.[N].pending_item_id
    string    Publish Task ID
  task_details.[N].pending_version
    integer    Node version
  task_details.[N].script_id
    string    Specific script ID
  task_details.[N].task_id
    string    job id
  task_details.[N].start_job_status
    integer    Job start status, 2 is Successful, 3 is Failed
  task_details.[N].submit_timestamp
    integer    Submission timestamp, 13 digit timestamp
  task_details.[N].submit_user_id
    string    Submitter ID
  task_details.[N].submit_user_name
    string    Submitter Name
  task_details.[N].task_type
    integer    Task types (1-job, 2-script, 3-resources)
  task_details.[N].update_type
    integer    Change type, default value 1, (1-add, 2-modify, 3-delete)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "release_package": "string",
  "task_details": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateScheduleTask

This API is used to upgrade kernel versions of instances as scheduled in batches. It can only updates hot patches of instances that use the auto-commit upgrade action to fix bugs. During the upgrade, there is no downtime and instance bugs can be fixed.
* Learn how to [authenticate](#EN-US_TOPIC_0000002013906913) this API.
* Obtain the required [region and endpoint](https://developer.huaweicloud.com/intl/en-us/endpoint).

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/db-upgrade/schedule-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_ids.[N]
    required    array<string>    body    **Definition**:
    Instance IDs. Obtain the IDs of the instances that the parameter template can be applied to by referring to [Querying Instances That a Parameter Template Can Be Applied To](#EN-US_TOPIC_0000002014026293).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    required    string    body    **Definition**:
    Backup time window. Automated backups will be created during the backup time window.
    **Constraints**:
    N/A
    **Range**:
    The value cannot be left blank. It must be a valid value in the hh:mm-HH:MM format. The current time is the UTC time.    The HH value must be 1 greater than the hh value.  The values of mm and MM must be the same and must be set to 00.   Example value:    08:00-09:00  23:00-00:00   If backup_strategy in the request body is left blank, 02:00-03:00 is returned for start_time by default.
    **Default Value**:
    N/A
  --target_version
    required    string    body    **Definition**:
    Target version that the database is being upgraded to.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --upgrade_action
    required    string    body    **Definition**:
    Upgrade action.
    **Constraints**:
    N/A
    **Range**:
    upgrade: Rolling upgrade  upgradeAutoCommit: Auto-commit  commit: Commit  rollback: Rollback
    **Default Value**:
    N/A
  --upgrade_type
    required    string    body    **Definition**:
    Upgrade type.
    **Constraints**:
    N/A
    **Range**:
    grey: Gray upgrade  inplace: In-place upgrade  hotfix: Hot patch update
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss CreateScheduleTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateScheduleTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "start_time": 1731738579000,
    "target_version": "8.103",
    "upgrade_action": "upgradeAutoCommit",
    "upgrade_type": "hotfix"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss CreateScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_tasks.[N].task_id
    string    **Definition**:
    Task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance_tasks.[N].task_name
    string    **Definition**:
    Task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance_tasks.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_tasks": [
    {
      "instance_id": "8656749fbc834b18a18af154566a2729in14",
      "task_id": "87cd3efd-6b6c-42b4-8d53-7f81a527f62f",
      "task_name": "HOTFIX_VERSION_UPGRADE"
    },
    {
      "instance_id": "5f49a39298384aee960298d54b9cdcd9in14",
      "task_id": "38ab5472-cd4c-4580-84cb-90af6672be7a",
      "task_name": "HOTFIX_VERSION_UPGRADE"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

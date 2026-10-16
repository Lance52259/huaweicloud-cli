# ListNumberOfInstancesInDifferentStatus

This API is used to query the number of instances in different states.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --include_failure
    optional    string    query    Whether to return the number of instances that fail to be created.
     - **true**: The number of instances that failed to be created will be returned.
     - **false** or other values: The number of instances that failed to be created will not be returned.
```

## Examples

```bash
hcloud DCS ListNumberOfInstancesInDifferentStatus --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  redis.paying_count
    integer    Number of instances for which payment is in progress.
  redis.freezing_count
    integer    Number of instances that are being frozen.
  redis.migrating_count
    integer    Number of instances on which data migration is in progress.
  redis.flushing_count
    integer    Number of instances whose data is being cleared.
  redis.upgrading_count
    integer    Number of instances that are being upgraded.
  redis.restoring_count
    integer    Number of instances for which data restoration is in progress.
  redis.extending_count
    integer    Number of instances that are being scaled up.
  redis.creating_count
    integer    Number of instances that are being created.
  redis.running_count
    integer    Number of running instances.
  redis.error_count
    integer    Number of abnormal instances.
  redis.frozen_count
    integer    Number of instances that have been frozen.
  redis.createfailed_count
    integer    Number of instances that failed to be created.
  redis.restarting_count
    integer    Number of instances that are being restarted.
  memcached.paying_count
    integer    Number of instances for which payment is in progress.
  memcached.freezing_count
    integer    Number of instances that are being frozen.
  memcached.migrating_count
    integer    Number of instances on which data migration is in progress.
  memcached.flushing_count
    integer    Number of instances whose data is being cleared.
  memcached.upgrading_count
    integer    Number of instances that are being upgraded.
  memcached.restoring_count
    integer    Number of instances for which data restoration is in progress.
  memcached.extending_count
    integer    Number of instances that are being scaled up.
  memcached.creating_count
    integer    Number of instances that are being created.
  memcached.running_count
    integer    Number of running instances.
  memcached.error_count
    integer    Number of abnormal instances.
  memcached.frozen_count
    integer    Number of instances that have been frozen.
  memcached.createfailed_count
    integer    Number of instances that failed to be created.
  memcached.restarting_count
    integer    Number of instances that are being restarted.
  paying_count
    integer    Number of instances for which payment is in progress.
  freezing_count
    integer    Number of instances that are being frozen.
  migrating_count
    integer    Number of instances on which data migration is in progress.
  flushing_count
    integer    Number of instances whose data is being cleared.
  upgrading_count
    integer    Number of instances that are being upgraded.
  restoring_count
    integer    Number of instances for which data restoration is in progress.
  extending_count
    integer    Number of instances that are being scaled up.
  creating_count
    integer    Number of instances that are being created.
  running_count
    integer    Number of running instances.
  error_count
    integer    Number of abnormal instances.
  frozen_count
    integer    Number of instances that have been frozen.
  createfailed_count
    integer    Number of instances that failed to be created.
  restarting_count
    integer    Number of instances that are being restarted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createfailed_count": 44,
  "creating_count": 0,
  "error_count": 0,
  "extending_count": 0,
  "flushing_count": 0,
  "freezing_count": 0,
  "frozen_count": 0,
  "memcached": {
    "createfailed_count": 22,
    "creating_count": 0,
    "error_count": 0,
    "extending_count": 0,
    "flushing_count": 0,
    "freezing_count": 0,
    "frozen_count": 0,
    "migrating_count": 0,
    "paying_count": 0,
    "restarting_count": 0,
    "running_count": 8,
    "upgrading_count": 0
  },
  "migrating_count": 0,
  "paying_count": 0,
  "redis": {
    "createfailed_count": 22,
    "creating_count": 0,
    "error_count": 0,
    "extending_count": 0,
    "flushing_count": 0,
    "freezing_count": 0,
    "frozen_count": 0,
    "migrating_count": 0,
    "paying_count": 0,
    "restarting_count": 0,
    "running_count": 8,
    "upgrading_count": 0
  },
  "restarting_count": 0,
  "running_count": 16,
  "upgrading_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

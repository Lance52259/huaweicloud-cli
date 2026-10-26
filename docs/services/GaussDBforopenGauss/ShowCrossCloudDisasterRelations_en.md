# ShowCrossCloudDisasterRelations

This API is used to query instances that have established a DR relationship.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.5/{{project_id}}/disaster-recovery/relations`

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
  --dr_role
    optional    string    query    **Definition**:
    Instance role in the DR relationship.
    **Constraints**:
    N/A
    **Range**:
    master: primary instance.  disaster: DR instance.
    **Default Value**:
    N/A
  --dr_status
    optional    string    query    **Definition**:
    DR status.
    **Constraints**:
    N/A
    **Range**:
    normal: The DR relationship is normal.  failover: The DR instance has been promoted to primary.  pending: The task is being processed.  pre_check_failed: The DR precheck failed.  pre_checking: DR precheck is in progress.
    **Default Value**:
    N/A
  --dr_type
    optional    string    query    **Definition**:
    DR type.
    **Constraints**:
    N/A
    **Range**:
    stream: streaming DR.
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --instance_name
    optional    string    query    **Definition**:
    Instance name. This parameter can be used to query the local instance. For details about how to obtain the instance name, see [Querying DB Instances](#EN-US_TOPIC_0000001977386834).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1–100
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    The value cannot be negative.
    **Range**:
    N/A
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowCrossCloudDisasterRelations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowCrossCloudDisasterRelations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dr_role": "value",
    "dr_status": "value",
    "dr_type": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ShowCrossCloudDisasterRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Shard storage space (GB).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].disaster_type
    string    **Definition**:
    DR type.
    **Constraints**:
    N/A
    **Range**:
    stream: streaming DR.
    **Default Value**:
    N/A
  relations.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].disaster_role
    string    **Definition**:
    Instance role in the DR relationship.
    **Constraints**:
    N/A
    **Range**:
    master: primary instance.  disaster: DR instance.
    **Default Value**:
    N/A
  relations.[N].created
    string    **Definition**:
    Creation time.
    **Constraints**:
    N/A
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Default Value**:
    N/A
  relations.[N].updated
    string    **Definition**:
    Update time.
    **Constraints**:
    N/A
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Default Value**:
    N/A
  relations.[N].slave_region_instance_info.instance_id
    string    **Definition**:
    DB instance ID in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].slave_region_instance_info.project_id
    string    **Definition**:
    Instance project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].slave_region_instance_info.project_name
    string    **Definition**:
    Instance project name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].slave_region_instance_info.region_code
    string    **Definition**:
    Region code.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].slave_region_instance_info.ip_address
    string    **Definition**:
    Data IP addresses, which are separated by commas (,).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].master_region_instance_info.instance_id
    string    **Definition**:
    DB instance ID in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].master_region_instance_info.project_id
    string    **Definition**:
    Instance project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].master_region_instance_info.project_name
    string    **Definition**:
    Instance project name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].master_region_instance_info.region_code
    string    **Definition**:
    Region code.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].master_region_instance_info.ip_address
    string    **Definition**:
    Data IP addresses, which are separated by commas (,).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].id
    string    **Definition**:
    DR ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].synchronization_id
    string    **Definition**:
    Unique ID of the DR relationship.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].instance_id
    string    **Definition**:
    DB instance ID in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].instance_name
    string    **Definition**:
    Instance name in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].instance_status
    string    **Definition**:
    Instance status in the current region.
    **Constraints**:
    N/A
    **Range**:
    BUILD: The instance is being created.  BUILD_FAILED: The instance failed to be created.  ACTIVE: The instance is normal.  FAILED: The instance is abnormal.  FROZEN: The instance is frozen.  MODIFYING: The storage is being scaled up, or instance specifications are being changed.  EXPANDING: Read replicas, CNs, or DN shards are being added to the instance.  REBOOTING: The instance is being rebooted.  REDUCING: Read replicas are being deleted.  UPGRADING: The instance is being upgraded.  RESTORING: The instance is being restored.  SWITCHOVER: A primary/standby switchover is being performed.  MIGRATING: The instance is being migrated.  BACKING UP: The instance is being backed up.  UPGRADE TO BE OBSERVED: The instance upgrade is in the observation period.  MODIFYING DATABASE PORT: The database port is being changed.  STORAGE FULL: The instance storage is full.  REPAIRING: The instance is being repaired.  SHUTDOWN: The instance is stopped.
    **Default Value**:
    N/A
  relations.[N].status
    string    **Definition**:
    DR status.
    **Constraints**:
    N/A
    **Range**:
    pending: The task is being processed.  normal: The DR relationship is normal.  failed: The DR relationship creation failed  completed: The DR relationship has been removed.  failover: The DR instance has been promoted to primary.  simulation: A DR drill is in progress.  dr_log_keep: Log cache is enabled.  pre_checking: DR precheck is in progress.  pre_check_failed: The DR precheck failed.
    **Default Value**:
    N/A
  relations.[N].precheck_failed_reason
    string    **Definition**:
    Pre-verification failure cause.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  relations.[N].actions.[N]
    array<string>    **Definition**:
    List of actions that are being executed by the instance.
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
  "relations": [
    {
      "action": [
        "STREAM_DISASTER_RELATION_MASTER_TAG"
      ],
      "created": "2022-06-16 09:39:51",
      "disaster_role": "disaster",
      "disaster_type": "stream",
      "id": "30b74120-4b50-495d-8174-7eeddf7feac5",
      "instance_id": "d1060faf0d3743dd8830b39e7423bc9ain14",
      "instance_name": "hly-0609-02",
      "master_region_instance_info": {
        "instance_id": "54d4b9fb131745fcba32cb90a05cabb8in14",
        "ip_address": "172.167.1.86,172.167.0.89,172.167.1.229",
        "project_id": "4a52a8a8f63d4c6d966dff0e20b69738",
        "project_name": "sa-fb-1_GaussDB",
        "region_code": "sa-fb-1"
      },
      "name": "DR-task-0962",
      "precheck_failed_reason": "",
      "slave_region_instance_info": {
        "instance_id": "d1060faf0d3743dd8830b39e7423bc9ain14",
        "ip_address": "172.166.1.192,172.166.0.6,172.166.1.135",
        "project_id": "4a52a8a8f63d4c6d966dff0e20b69738",
        "project_name": "sa-fb-1_GaussDB",
        "region_code": "sa-fb-1"
      },
      "status": "normal",
      "synchronization_id": "9446f822-ccd2-43dc-929c-0b78ba7fdf64",
      "updated": "2022-06-16 09:44:55"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

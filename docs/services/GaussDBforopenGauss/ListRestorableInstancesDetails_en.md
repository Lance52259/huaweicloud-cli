# ListRestorableInstancesDetails

This API is used to query the instances that can be used for backups and restorations.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/restorable-instances`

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
  --source_instance_id
    required    string    query    **Definition**:
    ID of the instance to be restored.
    **Constraints**:
    If backup_id is not left blank, source_instance_id is optional.
    If backup_id is left blank and restore_time is not left blank, source_instance_id is mandatory.
    source_instance_id and backup_id cannot be both left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_id
    optional    string    query    **Definition**:
    Instance backup ID. You can use the backup ID to query the instance topology information and filter the queried instances (The number of nodes and replicas of instances are displayed). If this parameter is left empty, restore_time is used.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_restore_type
    optional    string    query    **Definition**:
    Backup and restoration granularity.
    **Constraints**:
    N/A
    **Range**:
      - INSTANCE
      - DATABASE_TABLE
      - DATABASE
    **Default Value**:
    INSTANCE
  --instance_name
    optional    string    query    **Definition**:
    Target instance name. This parameter is used to retrieve the instance with the specified name.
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
    [1,100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    N/A
    **Default Value**:
    0: The query starts from the first data record.
  --restore_time
    optional    string    query    **Definition**:
    Specific point of time. If the backup ID is empty, this parameter is used to query the instance topology information and filter the queried instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --source_backup_schema
    optional    string    query    **Definition**:
    Backup type of the source instance.
    **Constraints**:
    N/A
    **Range**:
      - INSTANCE
      - DATABASE_TABLE
    **Default Value**:
    INSTANCE
  --target_instance_id
    optional    string    query    **Definition**:
    Target instance ID. This parameter is used to retrieve the instance with the specified ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListRestorableInstancesDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListRestorableInstancesDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_restore_type": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1,
    "restore_time": "value",
    "source_backup_schema": "value",
    "source_instance_id": "value",
    "target_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListRestorableInstancesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].instance_name
    string    **Definition**:
    Instance name.
    **Range**:
    N/A
  instances.[N].instance_id
    string    **Definition**:
    Parameter Instance ID.
    **Range**:
    N/A
  instances.[N].volume_type
    string    **Definition**:
    Storage type.
    **Range**:
    N/A
  instances.[N].data_volume_size
    number    **Definition**:
    Storage space, in bytes.
    **Range**:
    N/A
  instances.[N].version
    string    **Definition**:
    Instance version.
    **Range**:
    N/A
  instances.[N].mode
    string    **Definition**:
    Deployment model.
    **Range**:
    - Ha
    - Independent
  instances.[N].instance_mode
    string    **Definition**:
    Instance type.
    **Range**:
    - enterprise
    - standard
    - basic
  total_count
    integer    Total number of queried instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_list": [
    {
      "data_volume_size": 500,
      "instance_id": "3ea6d6463c9a4baf9a47c5b74464307cin14",
      "instance_mode": "enterprise",
      "instance_name": "gaussdb_hzx",
      "mode": "Ha",
      "version": "V2.0-1.3",
      "volume_type": "ULTRAHIGH"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

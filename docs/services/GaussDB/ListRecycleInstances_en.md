# ListRecycleInstances

This API is used to query instances in the recycle bin.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/recycle-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **10**. The value must be a positive integer ranging from 1 to 100.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

```bash
hcloud GaussDB ListRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total data records.
  instances.[N].id
    string    Instance ID.
  instances.[N].name
    string    Instance name.
  instances.[N].ha_mode
    string    Instance type.
  instances.[N].engine_name
    string    Engine name.
  instances.[N].engine_version
    string    Engine version.
  instances.[N].pay_model
    string    Billing mode.
  instances.[N].create_at
    integer    Creation time.
  instances.[N].deleted_at
    integer    Deletion time.
  instances.[N].volume_type
    string    Storage type.
  instances.[N].volume_size
    string    Storage space.
  instances.[N].data_vip
    string    Virtual IP address of the data plane.
  instances.[N].data_vip_ipv6
    string    IPv6 address of the data plane.
  instances.[N].enterprise_project_id
    string    Enterprise project ID.
  instances.[N].enterprise_project_name
    string    Enterprise project name.
  instances.[N].backup_level
    string    Backup level.
  instances.[N].recycle_backup_id
    string    Backup ID.
  instances.[N].recycle_status
    string    Recycling status.
  instances.[N].recycle_backups.[N].backup_level
    string    Backup level.
  instances.[N].recycle_backups.[N].backup_id
    string    Backup ID.
  instances.[N].recycle_backups.[N].backup_name
    string    Backup name.
  instances.[N].recycle_backups.[N].size
    integer    Backup size, in bytes.
  instances.[N].recycle_backups.[N].status
    string    Recycling status.
  instances.[N].recycle_backups.[N].begin_time
    integer    Backup start time.
  instances.[N].recycle_backups.[N].end_time
    integer    Backup end time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_level": "2",
      "create_at": 1712656933705,
      "data_vip": "172.16.1.234",
      "data_vip_ipv6": null,
      "deleted_at": 1712659228276,
      "engine_name": "taurus",
      "engine_version": "2.0.51.240300",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "ha_mode": "StandSingle",
      "id": "090e539b45e047ee9cc17750b321ef7ein07",
      "name": "gauss-dd-single",
      "pay_model": "0",
      "recycle_backup_id": "c62e218ccd6c49098baa925453c65e29br07",
      "recycle_backups": [
        {
          "backup_id": "c62e218ccd6c49098baa925453c65e29br07",
          "backup_level": 2,
          "backup_name": "taurus-090e539b45e047ee9cc17750b321ef7ein07-2024112609134619",
          "begin_time": 1764148420050,
          "end_time": 1764148668780,
          "size": 74678272,
          "status": "Active"
        },
        {
          "backup_id": "97ae2184446c49098baa925453c65e29br07",
          "backup_level": 2,
          "backup_name": "taurus-090e539b45e047ee9cc17750b321ef7ein07-2025112609134619",
          "begin_time": 1764148426056,
          "end_time": 1764148668780,
          "size": 75678272,
          "status": "Active"
        }
      ],
      "recycle_status": "Active",
      "volume_size": "0",
      "volume_type": ""
    },
    {
      "backup_level": "2",
      "create_at": 1712658210524,
      "data_vip": "172.16.1.194",
      "data_vip_ipv6": null,
      "deleted_at": 1712659158927,
      "engine_name": "taurus",
      "engine_version": "2.0.51.240300",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "ha_mode": "StandSingle",
      "id": "632423cc56c348bd967b3a03e7abdab9in07",
      "name": "gauss-dd-single",
      "pay_model": "0",
      "recycle_backup_id": "70d03dc459304f7298c0f5b49286f37cbr07",
      "recycle_backups": [
        {
          "backup_id": "70d03dc459304f7298c0f5b49286f37cbr07",
          "backup_level": 2,
          "backup_name": "taurus-632423cc56c348bd967b3a03e7abdab9in07-2024112609134619",
          "begin_time": 1764148420050,
          "end_time": 1764148668780,
          "size": 74678272,
          "status": "Active"
        }
      ],
      "recycle_status": "Active",
      "volume_size": "0",
      "volume_type": ""
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

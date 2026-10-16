# ListLtsConfigs

This api is used to query LTS log configuration information.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/logs/lts-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of records to be queried. The value range is [0, 50]. 
    If this parameter is not transferred, the cloud service log configuration of the first 50 instances is queried by default.
  --offset
    optional    integer    query    Specifies the index position.
    If offset is set to N, the resource query starts from the N+1 piece of data. 
    The value is 0 by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

```bash
hcloud DDS ListLtsConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_lts_configs.[N].instance.id
    string    Specifies the instance ID.
  instance_lts_configs.[N].instance.name
    string    Specifies the instance name.
  instance_lts_configs.[N].instance.mode
    string    Specifies the instance type. The value can be Single, Replica, Sharding.
  instance_lts_configs.[N].instance.datastore.type
    string    Database engine. The value is mongodb.
  instance_lts_configs.[N].instance.datastore.version
    string    Indicates the major database version.
  instance_lts_configs.[N].instance.status
    string    Instance status.
  instance_lts_configs.[N].instance.enterprise_project_id
    string    ID of the enterprise project to which the instance belongs. 
    For the default enterprise project, the value is 0. 
    For other enterprise projects, see related documents of enterprise project service.
  instance_lts_configs.[N].instance.actions.[N]
    array<string>    All actions being performed by the instance.
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    LTS log type, which cannot be empty. The options are as follows:
    - audit_log
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    Specifies the LTS log group ID.
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    Specifies the LTS log stream ID.
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    Indicates whether to upload log.
  total_count
    integer    The number of cloud service log configuration results that can be queried is equal to the number of all DDS instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [
          "OPS_AUDIT_LOG"
        ],
        "datastore": {
          "type": "mongodb",
          "version": 4
        },
        "enterprise_project_id": "0",
        "id": "520c58ba00a3497e97ce0b9604874dd6in02",
        "mode": "Single",
        "name": "dds-1f84",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "audit_log",
          "lts_group_id": "ec6dc499-1a63-4229-a0c2-a2afa8bcfc95",
          "lts_stream_id": "cae69d2e-378b-41dd-b3c9-3ca1cd5335bc"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

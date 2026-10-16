# ListRecycleInstances

This API is used to query DB instances in the recycle bin.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/recycle-instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is 100.
  --offset
    optional    integer    query    Index offset. If offset is set to N, the resource query starts from the N+1 piece of data. The default value is 0, indicating that the query starts from the first piece of data. The value must be a positive integer.
```

## Examples

```bash
hcloud DDS ListRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records.
  instances.[N].id
    string    DB instance ID.
  instances.[N].name
    string    DB instance name.
  instances.[N].mode
    string    Instance type. Cluster, replica set, and single node instances are supported. The value can be:
      - Sharding
      - ReplicaSet
      - Single
  instances.[N].datastore.type
    string    Database type.
  instances.[N].datastore.version
    string    Database version. Versions 3.4 or later are supported. The value can be 3.4, 4.0, 4.2, 4.4 or 5.0.
  instances.[N].pay_mode
    string    Billing mode.
    - 0: indicates the instance is billed on a pay-per-use basis.
    - 1: indicates the instance is billed based on a yearly/monthly basis.
  instances.[N].enterprise_project_id
    string    Enterprise project ID. The value 0 indicates the default enterprise project.
  instances.[N].backup_id
    string    Backup ID.
  instances.[N].created_at
    string    Creation time.
  instances.[N].deleted_at
    string    Deletion time.
  instances.[N].retained_until
    string    Retention end time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_id": "bf9ee62a7f7044c583c6765c916c36edbr02",
      "created_at": "2022-01-01T10:00:00",
      "datastore": {
        "type": "DDS-Community",
        "version": "4.0"
      },
      "deleted_at": "2022-02-01T10:00:00",
      "enterprise_project_id": "0",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605in02",
      "mode": "ReplicaSet",
      "name": "test1",
      "pay_mode": "0",
      "retained_until": "2017-01-01T10:00:00"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

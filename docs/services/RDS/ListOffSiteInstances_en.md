# ListOffSiteInstances

This API is used to query details about DB instances for which cross-region backups are created in the target backup region.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/backups/offsite-backup-instance`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language
  --limit
    optional    Integer    query    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    Integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

```bash
hcloud RDS ListOffSiteInstances --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "offsite_backup_instance": [
    {
      "datastore": {
        "type": "MySQL",
        "version": "5.7"
      },
      "destination_project_id": "0503fd7f7580d3262fc5c001170fbab9",
      "destination_region": "cn-guangzhou-1",
      "id": "ed7cc6166ec24360a5ed5c5c9c2ed726in01",
      "keep_days": 7,
      "name": "mysql-0820-022709-01",
      "source_project_id": "ba1f7fc8-3307-42a7-aa6f-42c8b9b8f85c",
      "source_region": "cn-xianhz-1"
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

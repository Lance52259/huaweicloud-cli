# UpdateExpirationTime

Updating the Backup Expiration Time of a Vault

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/vaults/{{vault_id}}/update-backup-expiration-time`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID. Default value: N/A 
    [For details about how to obtain the vault ID, see [Obtaining a Vault ID](https://support.huaweicloud.com/en-us/api-cbr/ListVault.html).] (tag:hws) 
    [For details about how to obtain the vault ID, see [Obtaining a Vault ID](https://support.huaweicloud.com/intl/en-us/api-cbr/ListVault.html).] (tag:hws_hk)
  --expect_expiration_date
    required    string    body    Expected expiration time. The format is YYYY-MM-DD.
  --time_zone
    required    string    body    Time zone where the user is located, for example, UTC+08:00.
```

## Examples

```bash
hcloud CBR UpdateExpirationTime --cli-profile=profileName --project_id=value --vault_id=value --expect_expiration_date=value --time_zone=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  affected_backups_count
    integer    Number of backups whose expiration time is successfully changed.。
  new_expiration_day
    string    New backup expiration time. The format is YYYY-MM-DD.
  operation_log_id
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "affected_backups_count": 30,
  "new_expiration_day": "2026-01-30",
  "operation_log_id": "8985df6c-7ba6-46db-abdb-2c6613326b91"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

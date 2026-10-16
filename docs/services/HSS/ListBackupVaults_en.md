# ListBackupVaults

This API is used to query the backup vault list. If a server needs to be bound, the following conditions must be met: 1. The vault is in the Available state. 2. The backup policy is in the Enabled state. 3. The vault has available backup capacity. 4. The number of servers bound to the vault is less than 256.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ransomware/optional/vaults`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --vault_id
    optional    string    query    Backup vault ID
  --vault_name
    optional    string    query    Backup vault name
```

## Examples

1. Run `hcloud HSS ListBackupVaults --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListBackupVaults --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "vault_id": "value",
    "vault_name": "value"
  }
}
```

```bash
hcloud HSS ListBackupVaults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Query the total number of backup vaults.
  data_list.[N].vault_id
    string    Vault ID
  data_list.[N].vault_name
    string    Vault name
  data_list.[N].vault_size
    integer    Total capacity of the vault, in GB.
  data_list.[N].vault_used
    integer    Used capacity, in MB. It indicates the capacity occupied by backups. For example, if one server is bound and two backups are created, occupying 60 GB, the used capacity is 60 GB.
  data_list.[N].vault_allocated
    integer    Allocated capacity, in GB. It indicates the capacity of the bound server. For example, if one server is bound and the server size is 40 GB, the allocated capacity is 40 GB.
  data_list.[N].vault_charging_mode
    string    Vault creation mode.
      - **post_paid**: pay-per-use
      - **pre_paid**: yearly/monthly
  data_list.[N].vault_status
    string    Vault status.
      - **available**
      - **lock**
      - **frozen**
      - **deleting**
      - **error**
  data_list.[N].backup_policy_id
    string    Specifies the backup policy ID. If this parameter is empty, the backup policy is not bound. If this parameter is not empty, check whether the backup policy is enabled based on the backup_policy_enabled field.
  data_list.[N].backup_policy_name
    string    Backup policy name
  data_list.[N].backup_policy_enabled
    boolean    Whether the backup policy is enabled.
  data_list.[N].resources_num
    integer    Bound servers
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "backup_policy_enabled": true,
      "backup_policy_id": "77d-6963-4ea3XXX",
      "backup_policy_name": "policy_XXX",
      "resources_num": 1,
      "vault_allocated": 2097152,
      "vault_charging_mode": "pre_paid",
      "vault_id": "48a-5f59-4541XXX",
      "vault_name": "vault-XXX",
      "vault_size": 2097152,
      "vault_status": "available",
      "vault_used": 2097152
    }
  ],
  "total_num": 2097152
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

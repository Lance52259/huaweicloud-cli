# ShowCheckpoint

This API is used to query a specified restore point based on its ID.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/checkpoints/{{checkpoint_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --checkpoint_id
    required    string    path    Restore point ID
```

## Examples

```bash
hcloud CBR ShowCheckpoint --cli-profile=profileName --project_id=value --checkpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  checkpoint.created_at
    string    Creation time, for example, **2020-02-05T10:38:34.209782**
  checkpoint.id
    string    Restore point ID
  checkpoint.project_id
    string    Project ID
  checkpoint.status
    string    Status. The value can be **available**, **deleting**, **creating**, **restoring**, or **error**.
  checkpoint.vault.id
    string    Vault ID
  checkpoint.vault.name
    string    Vault name
  checkpoint.vault.resources.[N].extra_info
    string    Extra information of the resource
  checkpoint.vault.resources.[N].id
    string    ID of the resource to be backed up
  checkpoint.vault.resources.[N].name
    string    Name of the resource to be backed up
  checkpoint.vault.resources.[N].protect_status
    string    Protected status, which can be **available**, **error**, **protecting**, **restoring**, or **removing**
  checkpoint.vault.resources.[N].resource_size
    string    Allocated capacity for the associated resource, in GB
  checkpoint.vault.resources.[N].type
    string    [Type of the resource to be backed up. Possible values are as follows: **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, and **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up. Possible values are as follows: **OS::Nova::Server**, **OS::Cinder::Volume**, and **OS::Sfs::Turbo**](tag:dt,hk-g42,g42,sbc)
     [Type of the resource to be backed up. Possible values are as follows: **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, and **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up. Possible values are **OS::Nova::Server** and **OS::Cinder::Volume**](tag:tlf,cmcc)
  checkpoint.vault.resources.[N].backup_size
    string    Backup size
  checkpoint.vault.resources.[N].backup_count
    string    Number of backups
  checkpoint.vault.skipped_resources.[N].id
    string    Resource ID
  checkpoint.vault.skipped_resources.[N].type
    string    Resource type
  checkpoint.vault.skipped_resources.[N].name
    string    Resource name
  checkpoint.vault.skipped_resources.[N].code
    string    For details, see [Error Codes](ErrorCode.xml).
  checkpoint.vault.skipped_resources.[N].reason
    string    Reason for the skipping. For example, the resource is being backed up.
  checkpoint.extra_info.name
    string    Backup name
  checkpoint.extra_info.description
    string    Backup description
  checkpoint.extra_info.retention_duration
    integer    Number of days that backups can be retained
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "checkpoint": {
    "created_at": "2019-05-10T07:59:12.036982",
    "extra_info": null,
    "id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "status": "available",
    "vault": {
      "id": "3b5816b5-f29c-4172-9d9a-76c719a659ce",
      "name": "vault-be94",
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "resources": [
        {
          "extra_info": null,
          "id": "94eba8b2-acc9-4d82-badc-127144cc5526",
          "name": "ecs-1f0f-0002",
          "protect_status": "available",
          "resource_size": "40",
          "type": "OS::Nova::Server"
        }
      ]
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

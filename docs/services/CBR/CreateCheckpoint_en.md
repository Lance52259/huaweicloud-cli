# CreateCheckpoint

This API is used to back up a vault and generate a restore point.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/checkpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --checkpoint.vault_id
    required    string    body    Vault ID
  --checkpoint.parameters.auto_trigger
    optional    boolean    body    Whether automatic triggering is enabled. Possible values are **true** (yes) and **false** (no).
  --checkpoint.parameters.description
    optional    string    body    Backup description
  --checkpoint.parameters.incremental
    optional    boolean    body    Whether the backup is an incremental backup. Possible values are **true** (yes) and **false** (no).
  --checkpoint.parameters.name
    optional    string    body    Backup name
  --checkpoint.parameters.policy_id
    optional    string    body    Automatic backup policy ID
  --checkpoint.parameters.resource_details.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  --checkpoint.parameters.resource_details.[N].extra_info.include_volumes.[N].id
    optional    string    body    EVS disk ID. Only UUID is supported.
  --checkpoint.parameters.resource_details.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    OS type
  --checkpoint.parameters.resource_details.[N].id
    optional    string    body    ID of the resource to be backed up
  --checkpoint.parameters.resource_details.[N].name
    optional    string    body    Name of the resource to be backed up. The value consists of 0 to 255 characters.
  --checkpoint.parameters.resource_details.[N].type
    optional    string    body    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,hk-g42,sbc,g42)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  --checkpoint.parameters.resources.[N]
    optional    array<string>    body    UUID list of resources to be backed up
  --checkpoint.parameters.retention_duration_days
    optional    integer    body    **Definition**：
    Retention period for manual backups, in days. Once configured, backups will be automatically deleted upon expiration of the retention period. This setting establishes an automatic expiration time for manual backups, preventing storage waste caused by backup accumulation. If this parameter is not set, backups will be retained permanently.
    **Constraints**：
    This parameter is not supported when auto_trigger is set to true, as the retention period for automatic backups is specified by the associated backup policy. This parameter can be specified when auto_trigger is omitted or set to false.
    **Range**：
    -  1~36500：Specifies the number of retention days. Backups will expire and be automatically deleted after the creation time plus this number of days.
    - -1：Retain permanently. Backups will not automatically expire.
    *Default Value*：
    -1
     > This feature is in the open beta test (OBT) phase and may be unavailable in some regions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR CreateCheckpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR CreateCheckpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "checkpoint": {
      "parameters": {
        "auto_trigger": true,
        "description": "string",
        "incremental": true,
        "name": "string",
        "policy_id": "string",
        "resource_details": [
          {
            "extra_info": {
              "exclude_volumes": [
                {}
              ],
              "include_volumes": [
                {
                  "id": "string",
                  "os_version": "string"
                }
              ]
            },
            "id": "string",
            "name": "string",
            "type": "string"
          }
        ],
        "resources": [
          {}
        ],
        "retention_duration_days": 30
      },
      "vault_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR CreateCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "created_at": "2019-05-10T07:59:12.733403",
    "extra_info": {
      "description": "backup_description",
      "name": "backup_name",
      "retention_duration": -1
    },
    "id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "status": "protecting",
    "vault": {
      "id": "3b5816b5-f29c-4172-9d9a-76c719a659ce",
      "name": "vault-be94",
      "resources": [
        {
          "extra_info": null,
          "id": "94eba8b2-acc9-4d82-badc-127144cc5526",
          "name": "ecs-1f0f-0002",
          "protect_status": "available",
          "resource_size": "40",
          "type": "OS::Nova::Server"
        }
      ],
      "skipped_resources": []
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

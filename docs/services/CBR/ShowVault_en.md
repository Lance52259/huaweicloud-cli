# ShowVault

This API is used to query a specified vault based on its ID.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/vaults/{{vault_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
```

## Examples

```bash
hcloud CBR ShowVault --cli-profile=profileName --project_id=value --vault_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vault.billing.allocated
    integer    Allocated capacity, in MB.
  vault.billing.charging_mode
    string    Creation mode
  vault.billing.cloud_type
    string    [Cloud type, which can be **public** or **hybrid**](tag: hws, hws_hk, ctc)
     [Cloud platform](tag: fcs_vm, cmcc)
     [Cloud type, which is **public**](tag:dt,ocb,tlf,sbc,g42,tm,hk-g42)
  vault.billing.consistent_level
    string    [Backup specifications, which can be **crash_consistent** (crash consistent backup) or **app_consistent** (application consistency backup)](tag:hws,hws_hk,fcs_vm,ctc,g42,hk-g42)
     [Backup specifications. The value is **crash_consistent** by default (crash consistent backup).](tag:dt,ocb,tlf,sbc,tm)
  vault.billing.object_type
    string    [Object type, which can be **server**, **disk**, **turbo**, **workspace**, **vmware**, **rds**, or **file**](tag:hws,hws_hk)
    [Object type, which can be **server**, **disk**, **turbo** or **workspace**](tag:dt,ctc,fcs_vm,ocb,g42,hk-g42,sbc,tm)
    
    [Object type, which can be **server** or **disk**](tag:tlf)
  vault.billing.order_id
    string    Order ID
  vault.billing.product_id
    string    Product ID
  vault.billing.protect_type
    string    [Protection type, which can be **backup** or **replication**](tag:hws,hws_hk,ocb,ctc)
     [Protection type, which is **backup**](tag:tlf,tm,cmcc,fcs_vm,g42,dt,hk-g42,sbc)
  vault.billing.size
    integer    Capacity, in GB
  vault.billing.spec_code
    string    Specification code, which can be **vault.backup.server.normal** (server vault), **vault.backup.volume.normal** (disk vault), or **vault.backup.turbo.normal** (file system vault)
  vault.billing.status
    string    Vault status
  vault.billing.storage_unit
    string    Name of the bucket for the vault
  vault.billing.used
    integer    Used capacity, in MB.
  vault.billing.frozen_scene
    string    Scenario when an account is frozen
  vault.billing.is_multi_az
    boolean    Multi-AZ attribute of a vault
  vault.description
    string    User-defined vault description
  vault.id
    string    Vault ID
  vault.name
    string    Vault name
  vault.project_id
    string    Project ID
  vault.provider_id
    string    ID of the vault resource type
  vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  vault.resources.[N].extra_info.include_volumes.[N].id
    string    EVS disk ID. Only UUID is supported.
  vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    OS type
  vault.resources.[N].id
    string    ID of the resource to be backed up
  vault.resources.[N].name
    string    Name of the resource to be backed up
  vault.resources.[N].protect_status
    string    Protection status
  vault.resources.[N].size
    integer    Allocated capacity for the associated resources, in GB
  vault.resources.[N].type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,g42,hk-g42,sbc)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  vault.resources.[N].backup_size
    integer    Backup size
  vault.resources.[N].backup_count
    integer    Number of backups
  vault.tags.[N].key
    string    Key
     It consists of up to 36 characters.
     It cannot be an empty string.
     Spaces before and after a key will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  vault.tags.[N].value
    string    Value
     It is mandatory when a tag is added and optional when a tag is deleted.
     It consists of up to 43 characters.
     It can be an empty string.
     Spaces before and after a value will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, underscores, and periods.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  vault.enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
  vault.auto_bind
    boolean    Indicates whether automatic association is enabled. Its default value is **false** (not enabled).
  vault.bind_rules.tags.[N].key
    string    The key cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\\,|/
    [The key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vault.bind_rules.tags.[N].value
    string    The value cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\,|/
    
    [The value can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vault.user_id
    string    User ID
  vault.created_at
    string    Creation time, for example, **2020-02-05T10:38:34.209782**
  vault.auto_expand
    boolean    [Whether to enable auto capacity expansion for the vault. Only pay-per-use vaults support this function.](tag:hws,hws_hk)
     [Whether to enable auto capacity expansion for the vault.](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,tm)
  vault.smn_notify
    boolean    Exception notification function
  vault.threshold
    integer    Vault capacity threshold. If the vault capacity usage exceeds this threshold, an exception notification is sent.
  vault.sys_lock_source_service
    string    Identifies the SMB service.
  vault.locked
    boolean    Whether the vault is locked. A locked vault cannot be unlocked.
  vault.availability_zone
    string    Availability zone of the vault. The value can contain a maximum of 32 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vault": {
    "auto_bind": true,
    "auto_expand": false,
    "billing": {
      "allocated": 0,
      "charging_mode": "post_paid",
      "cloud_type": "public",
      "consistent_level": "crash_consistent",
      "frozen_scene": null,
      "object_type": "server",
      "order_id": null,
      "product_id": null,
      "protect_type": "backup",
      "size": 40,
      "spec_code": "vault.backup.server.normal",
      "status": "available",
      "storage_unit": null,
      "used": 0
    },
    "bind_rules": {},
    "created_at": "2020-07-24T09:12:49.491874",
    "description": null,
    "enterprise_project_id": "0",
    "id": "2b076f26-391f-40fa-bf71-a798940faccf",
    "name": "sdk-vault1595581958",
    "project_id": "0605767b5780d5762fc5c0118072a564",
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "resources": [],
    "tags": [
      {
        "key": "fds",
        "value": null
      }
    ],
    "user_id": "aa2999fa5ae640f28926f8fd79188934"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

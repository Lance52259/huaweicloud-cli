# UpdateVault

This API is used to modify a vault based on its ID.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/vaults/{{vault_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
  --vault.auto_bind
    optional    boolean    body    Whether automatic association is supported
  --vault.auto_expand
    optional    boolean    body    [Whether to enable auto capacity expansion for the vault. Only pay-per-use vaults support this function.](tag:hws,hws_hk)
     [Whether to enable auto capacity expansion for the vault.](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm)
  --vault.billing.consistent_level
    optional    string    body    Vault specifications
  --vault.billing.size
    optional    integer    body    Vault size, in GB
  --vault.bind_rules.tags.[N].key
    optional    string    body    The key cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\\,|/
    [The key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.bind_rules.tags.[N].value
    optional    string    body    The value cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\,|/
    
    [The value can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.locked
    optional    boolean    body    用于标识当前存储库是否已锁定
  --vault.name
    optional    string    body    Vault name
  --vault.smn_notify
    optional    boolean    body    Exception notification function
  --vault.threshold
    optional    integer    body    Vault capacity threshold. If the vault capacity usage exceeds this threshold and smn_notify is true, an exception notification is sent.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR UpdateVault --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR UpdateVault --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vault": {
      "auto_bind": true,
      "auto_expand": true,
      "billing": {
        "consistent_level": "app_consistent",
        "size": 0
      },
      "bind_rules": {
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ]
      },
      "locked": true,
      "name": "string",
      "smn_notify": true,
      "threshold": 0
    }
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR UpdateVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "billing": {
      "allocated": 40,
      "charging_mode": "post_paid",
      "cloud_type": "public",
      "consistent_level": "crash_consistent",
      "object_type": "server",
      "order_id": null,
      "product_id": null,
      "protect_type": "backup",
      "size": 200,
      "spec_code": "vault.backup.server.normal",
      "status": "available",
      "storage_unit": null,
      "used": 0
    },
    "created_at": "2019-05-08T09:31:21.840431",
    "description": "vault_description",
    "enterprise_project_id": "0",
    "id": "2402058d-8373-4b0a-b848-d3c0dfdc71a8",
    "name": "vault_name02",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "resources": [
      {
        "extra_info": {
          "exclude_volumes": [
            "bdef09bb-293f-446a-88a4-86e9f14408c4"
          ]
        },
        "id": "97595625-198e-4e4d-879b-9d53f68ba551",
        "name": "ecs-1f0f-0003",
        "protect_status": "available",
        "size": 40,
        "type": "OS::Nova::Server"
      }
    ],
    "tags": [
      {
        "key": "key01",
        "value": "value01"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

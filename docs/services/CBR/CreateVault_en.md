# CreateVault

This API is used to create a vault.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault.billing.consistent_level
    required    string    body    [Backup specifications, which can be **crash_consistent** (crash consistent backup) or **app_consistent** (application consistency backup)](tag:hws,hws_hk,fcs_vm,ctc,hk-g42,g42)
    [Backup specifications. The value is **crash_consistent** by default (crash consistent backup).](tag:dt,ocb,tlf,sbc,tm,cmcc)
  --vault.billing.object_type
    required    string    body    [Object type, which can be **server**, **disk**, **turbo**, **workspace**, **vmware**, **rds**, or **file**](tag:hws,hws_hk)
    [Object type, which can be **server**, **disk**, **turbo** or **workspace**](tag:dt,ctc,fcs_vm,ocb,g42,hk-g42,sbc,tm)
    [Object type, which can be **server** or **disk**](tag:tlf,tm,cmcc)
  --vault.billing.protect_type
    required    string    body    [Protection type, which can be **backup** or **replication**](tag:hws,hws_hk,ocb,ctc)
    [Protection type, which is **backup**](tag:tlf,tm,cmcc,fcs_vm,g42,dt,hk-g42,sbc)
  --vault.billing.size
    required    integer    body    Capacity, in GB
  --vault.name
    required    string    body    Vault name
  --vault.resources.[N].id
    required    string    body    ID of the resource to be backed up
  --vault.resources.[N].type
    required    string    body    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,hk-g42,g42,sbc)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  --vault.auto_bind
    optional    boolean    body    Whether automatic association is supported
  --vault.auto_expand
    optional    boolean    body    [Whether to enable auto capacity expansion for the vault. Only pay-per-use vaults support auto capacity expansion.](tag:hws,hws_hk)
    [Whether to enable auto capacity expansion for the vault.](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,hcso_dt)
  --vault.availability_zone
    optional    string    body    Availability zone of the vault. The value can contain a maximum of 32 characters.
  --vault.backup_name_prefix
    optional    string    body    Backup name prefix. If configured, the names of all automatic backups generated for the vault will use this prefix.
  --vault.backup_policy_id
    optional    string    body    Backup policy ID. If the value of this parameter is null, automatic backup is not performed.
  --vault.billing.charging_mode
    optional    string    body    [Billing mode, which can be **post_paid** (pay-per-use) or **pre_paid** (yearly/monthly). The default value is **post_paid**.](tag:hws,hws_hk,ctc)
     [Billing mode, which is **post_paid**](tag:dt,ocb,tlf,sbc,tm,cmcc,fcs_vm,hk-g42,g42)
  --vault.billing.cloud_type
    optional    string    body    [Cloud type, which can be **public** or **hybrid**](tag: hws, hws_hk, ctc)
    [Cloud platform](tag: fcs_vm, cmcc)
    [Cloud type, which is **public**](tag:dt,ocb,tlf,sbc,g42,tm,hk-g42)
  --vault.billing.console_url
    optional    string    body    Redirection URL
  --vault.billing.is_auto_pay
    optional    boolean    body    Whether the fee is automatically deducted from the customer's account balance after an order is submitted. The non-automatic payment mode is used by default.
  --vault.billing.is_auto_renew
    optional    boolean    body    Whether to automatically renew the subscription after expiration. By default, it is not renewed.
  --vault.billing.is_multi_az
    optional    boolean    body    Multi-AZ attribute of a vault
  --vault.billing.period_num
    optional    integer    body    Required duration for the package. This parameter is mandatory if **charging_mode** is set to **pre_paid**.
  --vault.billing.period_type
    optional    string    body    Package type. This parameter is mandatory if **charging_mode** is set to **pre_paid**. Possible values are **year** (yearly) or **month** (monthly).
  --vault.bind_rules.tags.[N].key
    optional    string    body    The key cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\\,|/
    [The key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.bind_rules.tags.[N].value
    optional    string    body    The value cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\,|/
    
    [The value can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.demand_billing
    optional    boolean    body    Whether the vault capacity can be exceeded. The parameter value can be set to **true** only when a yearly/monthly vault is created.
  --vault.description
    optional    string    body    User-defined vault description
  --vault.enterprise_project_id
    optional    string    body    Enterprise project ID
  --vault.locked
    optional    boolean    body    Whether the vault is locked. A locked vault cannot be unlocked.
  --vault.resources.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  --vault.resources.[N].extra_info.include_volumes.[N].id
    optional    string    body    EVS disk ID. Only UUID is supported.
  --vault.resources.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    OS type
  --vault.resources.[N].name
    optional    string    body    Resource name
  --vault.smn_notify
    optional    boolean    body    Exception notification 
    The default value is **true**.
  --vault.sys_lock_source_service
    optional    string    body    Used to identify the SMB service. You can set it to **SMB** or leave it empty.
  --vault.tags.[N].key
    optional    string    body    Key
     It consists of up to 36 characters.
     It cannot be an empty string.
     Spaces before and after a key will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  --vault.tags.[N].value
    optional    string    body    Value
     It is mandatory when a tag is added and optional when a tag is deleted.
     It consists of up to 43 characters.
     It can be an empty string.
     Spaces before and after a value will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, underscores, and periods.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  --vault.threshold
    optional    integer    body    Vault capacity threshold. If the vault capacity usage exceeds this threshold, a notification will or will not be sent based on the smn_notify parameter configured. 
    Default value: **80**
    Maximum value: **100**
    Minimum value: **1**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR CreateVault --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR CreateVault --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vault": {
      "auto_bind": true,
      "auto_expand": true,
      "availability_zone": "string",
      "backup_name_prefix": "string",
      "backup_policy_id": "string",
      "billing": {
        "charging_mode": "string",
        "cloud_type": "string",
        "consistent_level": "string",
        "console_url": "string",
        "is_auto_pay": true,
        "is_auto_renew": true,
        "is_multi_az": true,
        "object_type": "server",
        "period_num": 0,
        "period_type": "year",
        "protect_type": "string",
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
      "demand_billing": true,
      "description": "string",
      "enterprise_project_id": "string",
      "locked": true,
      "name": "string",
      "resources": [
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
      "smn_notify": true,
      "sys_lock_source_service": "SMB",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "threshold": 0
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
hcloud CBR CreateVault --cli-profile=profileName --cli-jsonInput=request.json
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
    boolean    Whether to enable automatic association. Its default value is **false** (not enable).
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
    boolean    [Whether to enable auto capacity expansion for the vault. Only pay-per-use vaults support auto capacity expansion.](tag:hws,hws_hk)
    [Whether to enable auto capacity expansion for the vault.](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,tm,hcso_dt)
  vault.smn_notify
    boolean    Exception notification
  vault.threshold
    integer    Vault capacity threshold. If the vault capacity usage exceeds this threshold, an exception notification is sent.
  vault.backup_name_prefix
    string    Backup name prefix
  vault.demand_billing
    boolean    Whether the vault capacity can be exceeded.
  vault.cbc_delete_count
    integer    Vault deletion count
  vault.frozen
    boolean    Whether the vault is frozen
  vault.sys_lock_source_service
    string    Identifies the SMB service.
  vault.locked
    boolean    Whether the vault is locked. A locked vault cannot be unlocked.
  vault.availability_zone
    string    Availability zone of the vault. The value can contain a maximum of 32 characters.
  orders.[N].cloudServiceId
    string    Cloud service ID
  orders.[N].orderId
    string    Order ID
  orders.[N].subscribeResult
    integer    Subscription result. **1**: succeeded; **0**: Failed
  orders.[N].resourceId
    string    ID of a pre-generated yearly/monthly resource
  retCode
    integer    Yearly/monthly subscription result.
  errText
    string    Error code displayed during the creation of a yearly/monthly vault.
  error_code
    string    Error code displayed during the creation of a yearly/monthly vault.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vault": {
    "auto_bind": false,
    "billing": {
      "allocated": 40,
      "charging_mode": "post_paid",
      "cloud_type": "public",
      "consistent_level": "crash_consistent",
      "object_type": "server",
      "order_id": null,
      "product_id": null,
      "protect_type": "backup",
      "size": 100,
      "spec_code": "vault.backup.server.normal",
      "status": "available",
      "storage_unit": null,
      "used": 0
    },
    "created_at": "2019-05-23T12:51:10.071232",
    "description": "vault_description",
    "enterprise_project_id": "0",
    "id": "ad7627ae-5b0b-492e-b6bd-cd809b745197",
    "name": "vault_name",
    "project_id": "fc347bc64ccd4589ae52e4f44b7433c7",
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "resources": [
      {
        "backup_count": 0,
        "backup_size": 0,
        "extra_info": {
          "exclude_volumes": [
            "1855eb9a-2b5e-4938-a9f0-aea08b6f9243",
            "5a51e8b3-2f65-4045-896f-f8ffae14b064"
          ]
        },
        "id": "23a320a5-3efd-4568-b1aa-8dd9183cc64c",
        "name": "ecs-b977-0002",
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
    ],
    "user_id": "38d65be2ecd840d19046e239e841a734"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

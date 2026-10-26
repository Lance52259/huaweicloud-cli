# ListExternalVault

This API is used to query the vault list in other regions.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/vaults/external`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --external_project_id
    required    string    query    Project IDs of other regions
  --region_id
    required    string    query    Region ID
  --cloud_type
    optional    string    query    [Cloud type, which can be **public** or **hybrid**.](tag:hws,hws_hk)
    [Cloud type, which is **public**.](tag:g42,hk-g42,sbc,dt,fcs_vm,ctc,ocb,tm,tlf,cmcc,hcso_dt)
  --limit
    optional    integer    query    Number of records displayed per page
  --objcet_type
    optional    string    query    Resource type
  --offset
    optional    integer    query    Offset value
  --protect_type
    optional    string    query    [Protection type, which can be **backup**, **replication**, or **hybrid**.](tag:hws,hws_hk)
    [Protection type, which can be **backup** or **replication**](tag:ocb)
    [Protection type, which is **backup**.](tag:g42,hk-g42,sbc,dt,fcs_vm,ctc,tm,tlf,cmcc,hcso_dt)
  --vault_id
    optional    string    query    Vault ID. If the vault ID is specified, other filtering criteria do not take effect.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ListExternalVault --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ListExternalVault --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cloud_type": "value",
    "external_project_id": "value",
    "limit": 1,
    "objcet_type": "value",
    "offset": 1,
    "protect_type": "value",
    "region_id": "value",
    "vault_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ListExternalVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vaults.[N].billing.allocated
    integer    Allocated capacity, in MB.
  vaults.[N].billing.charging_mode
    string    Creation mode
  vaults.[N].billing.cloud_type
    string    [Cloud type, which can be **public** or **hybrid**](tag: hws, hws_hk, ctc)
     [Cloud platform](tag: fcs_vm, cmcc)
     [Cloud type, which is **public**](tag:dt,ocb,tlf,sbc,g42,tm,hk-g42)
  vaults.[N].billing.consistent_level
    string    [Backup specifications, which can be **crash_consistent** (crash consistent backup) or **app_consistent** (application consistency backup)](tag:hws,hws_hk,fcs_vm,ctc,g42,hk-g42)
     [Backup specifications. The value is **crash_consistent** by default (crash consistent backup).](tag:dt,ocb,tlf,sbc,tm)
  vaults.[N].billing.object_type
    string    [Object type, which can be **server**, **disk**, **turbo**, **workspace**, **vmware**, **rds**, or **file**](tag:hws,hws_hk)
    [Object type, which can be **server**, **disk**, **turbo** or **workspace**](tag:dt,ctc,fcs_vm,ocb,g42,hk-g42,sbc,tm)
    
    [Object type, which can be **server** or **disk**](tag:tlf)
  vaults.[N].billing.order_id
    string    Order ID
  vaults.[N].billing.product_id
    string    Product ID
  vaults.[N].billing.protect_type
    string    [Protection type, which can be **backup** or **replication**](tag:hws,hws_hk,ocb,ctc)
     [Protection type, which is **backup**](tag:tlf,tm,cmcc,fcs_vm,g42,dt,hk-g42,sbc)
  vaults.[N].billing.size
    integer    Capacity, in GB
  vaults.[N].billing.spec_code
    string    Specification code, which can be **vault.backup.server.normal** (server vault), **vault.backup.volume.normal** (disk vault), or **vault.backup.turbo.normal** (file system vault)
  vaults.[N].billing.status
    string    Vault status
  vaults.[N].billing.storage_unit
    string    Name of the bucket for the vault
  vaults.[N].billing.used
    integer    Used capacity, in MB.
  vaults.[N].billing.frozen_scene
    string    Scenario when an account is frozen
  vaults.[N].billing.is_multi_az
    boolean    Multi-AZ attribute of a vault
  vaults.[N].description
    string    User-defined vault description
  vaults.[N].id
    string    Vault ID
  vaults.[N].name
    string    Vault name
  vaults.[N].project_id
    string    Project ID
  vaults.[N].provider_id
    string    ID of the vault resource type
  vaults.[N].resources.[N].extra_info.exclude_volumes.[N]
    array<string>    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  vaults.[N].resources.[N].extra_info.include_volumes.[N].id
    string    EVS disk ID. Only UUID is supported.
  vaults.[N].resources.[N].extra_info.include_volumes.[N].os_version
    string    OS type
  vaults.[N].resources.[N].id
    string    ID of the resource to be backed up
  vaults.[N].resources.[N].name
    string    Name of the resource to be backed up
  vaults.[N].resources.[N].protect_status
    string    Protection status
  vaults.[N].resources.[N].size
    integer    Allocated capacity for the associated resources, in GB
  vaults.[N].resources.[N].type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,g42,hk-g42,sbc)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  vaults.[N].resources.[N].backup_size
    integer    Backup size
  vaults.[N].resources.[N].backup_count
    integer    Number of backups
  vaults.[N].tags.[N].key
    string    Key
     It consists of up to 36 characters.
     It cannot be an empty string.
     Spaces before and after a key will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  vaults.[N].tags.[N].value
    string    Value
     It is mandatory when a tag is added and optional when a tag is deleted.
     It consists of up to 43 characters.
     It can be an empty string.
     Spaces before and after a value will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, underscores, and periods.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  vaults.[N].enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
  vaults.[N].auto_bind
    boolean    Indicates whether automatic association is enabled. Its default value is **false** (not enabled).
  vaults.[N].bind_rules.tags.[N].key
    string    The key cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\\,|/
    [The key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vaults.[N].bind_rules.tags.[N].value
    string    The value cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\,|/
    
    [The value can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vaults.[N].user_id
    string    User ID
  vaults.[N].created_at
    string    Creation time, for example, **2020-02-05T10:38:34.209782**
  vaults.[N].auto_expand
    boolean    [Whether to enable auto capacity expansion for the vault. Only pay-per-use vaults support this function.](tag:hws,hws_hk)
     [Whether to enable auto capacity expansion for the vault.](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,tm)
  vaults.[N].smn_notify
    boolean    Exception notification function
  vaults.[N].threshold
    integer    Vault capacity threshold. If the vault capacity usage exceeds this threshold, an exception notification is sent.
  vaults.[N].sys_lock_source_service
    string    Identifies the SMB service.
  vaults.[N].locked
    boolean    Whether the vault is locked. A locked vault cannot be unlocked.
  vaults.[N].availability_zone
    string    Availability zone of the vault. The value can contain a maximum of 32 characters.
  count
    integer    Number of vaults
  limit
    integer    Number of records displayed on each page
  offset
    integer    Offset where the query starts
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "vaults": [
    {
      "billing": {
        "allocated": 0,
        "charging_mode": "post_paid",
        "cloud_type": "public",
        "consistent_level": "crash_consistent",
        "object_type": "server",
        "order_id": null,
        "product_id": null,
        "protect_type": "replication",
        "size": 10,
        "spec_code": "vault.replication.server.normal",
        "status": "available",
        "storage_unit": null,
        "used": 5588
      },
      "created_at": "2019-04-08T11:06:25.765503",
      "description": null,
      "enterprise_project_id": "876ae48d-cfb3-4aff-bb55-83167abd3876",
      "id": "0ca3eb86-8800-46da-9c37-9d657a825274",
      "name": "vault-name",
      "project_id": "68589cac08274b82b4e254268a3862d8",
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "resources": [],
      "tags": []
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

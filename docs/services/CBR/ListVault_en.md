# ListVault

This API is used to query the vault list.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/vaults`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cloud_type
    optional    string    query    [Cloud type, which can be **public** or **hybrid**](tag: hws, hws_hk, ctc)
     [Cloud platform](tag: fcs_vm, cmcc)
     [Cloud type, which is **public**](tag:dt,ocb,tlf,sbc,g42,tm,hk-g42)
  --enterprise_project_id
    optional    string    query    Enterprise project ID or **all_granted_eps. all_granted_eps** indicates querying the IDs of all enterprise projects on which the user has permissions.
  --id
    optional    array<string>    query    Vault ID
  --limit
    optional    integer    query    Number of records displayed per page. The value must be a positive integer.
  --name
    optional    string    query    Vault name
  --object_type
    optional    string    query    [Object type, which can be **server**, **disk**, **turbo**, **workspace**, **vmware**, **rds**, or **file**](tag:hws,hws_hk)
    [Object type, which can be **server**, **disk**, **turbo** or **workspace**](tag:dt,ctc,fcs_vm,ocb,g42,hk-g42,sbc)
    [Object type, which can be **server** or **disk**](tag:tlf,tm,cmcc)
  --offset
    optional    integer    query    Offset value. The value must be a positive integer.
  --policy_id
    optional    string    query    Policy ID
  --protect_type
    optional    string    query    [Protection type, which can be **backup** or **replication**](tag:hws,hws_hk,ctc)
     [Protection type, which is **backup**](tag:tlf,tm,cmcc,fcs_vm,ocb,g42,dt,hk-g42,sbc)
  --resource_ids
    optional    string    query    Resource ID. Multiple resources are separated with commas (,).
  --status
    optional    string    query    Status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ListVault --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ListVault --skeleton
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
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "object_type": "value",
    "offset": 1,
    "policy_id": "value",
    "protect_type": "value",
    "resource_ids": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ListVault --cli-profile=profileName --cli-jsonInput=request.json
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
  "count": 50,
  "vaults": [
    {
      "auto_bind": false,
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
        "size": 100,
        "spec_code": "vault.backup.server.normal",
        "status": "available",
        "storage_unit": null,
        "used": 0
      },
      "bind_rules": {},
      "created_at": "2020-09-04T06:57:37.343535",
      "description": null,
      "enterprise_project_id": "0",
      "id": "a335f9e1-1628-4c64-a7be-38656e5ec19c",
      "name": "vault-8538",
      "project_id": "0605767b5780d5762fc5c0118072a564",
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "resources": [],
      "tags": [],
      "user_id": "aa2999fa5ae640f28926f8fd79188934"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

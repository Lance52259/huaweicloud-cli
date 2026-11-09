# ShowVaultResourceInstances

This API is used to filter resources by tag.

 Tag Management Service (TMS) uses this API to filter and list resources of each service by tag. These services must have the query capabilities.


- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vault/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation identifier. Possible values are **filter** and **count**. The value **filter** indicates pagination query. The value **count** indicates that the total number of query results meeting the search criteria will be returned.
  --cloud_type
    optional    string    body    Cloud type
  --limit
    optional    string    body    Query count. (This parameter is not displayed when **action** is set to **count**.) If action is set to **filter**, the value defaults to **1000**. The value ranges from **1** to **1000**. If you set a value not within this range, an error will be reported. The number of returned records does not exceed the value of limit.
  --matches.[N].key
    optional    string    body    Key.
     A key can only be set to **resource_name**, indicating the resource name.
  --matches.[N].value
    optional    string    body    Value.
     A value consists of up to 255 characters.
     If **key** is set to **resource_name**, an empty character string indicates exact matching and any non-empty string indicates fuzzy matching.
  --not_tags.[N].key
    optional    string    body    Key.
    
     It contains a maximum of 127 Unicode characters.
    
     A tag key cannot be an empty string.
    
     Spaces before and after a key will be deprecated.
  --not_tags.[N].values.[N]
    optional    array<string>    body    List of values.
    
     The list can contain up to 10 values.
    
     A tag value contains up to 255 Unicode characters. Spaces before and after a key will be deprecated.
    
     Values in this list must be unique.
    
     Values in this list are in an OR relationship.
    
     This list can be empty and each value can be an empty character string.
    
     If this list is left blank, it indicates that all values are included.
     The asterisk (*) is a reserved character in the system. If the value starts with *, it indicates that fuzzy match is performed based on the value following *. The value cannot contain only asterisks.
  --not_tags_any.[N].key
    optional    string    body    Key.
    
     It contains a maximum of 127 Unicode characters.
    
     A tag key cannot be an empty string.
    
     Spaces before and after a key will be deprecated.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    List of values.
    
     The list can contain up to 10 values.
    
     A tag value contains up to 255 Unicode characters. Spaces before and after a key will be deprecated.
    
     Values in this list must be unique.
    
     Values in this list are in an OR relationship.
    
     This list can be empty and each value can be an empty character string.
    
     If this list is left blank, it indicates that all values are included.
     The asterisk (*) is a reserved character in the system. If the value starts with *, it indicates that fuzzy match is performed based on the value following *. The value cannot contain only asterisks.
  --object_type
    optional    string    body    Resource type
  --offset
    optional    string    body    Index position. (This parameter is not displayed when **action** is set to **count**.) If **action** is set to **filter**, the value defaults to **0** and the minimum value of offset is **0**. The first record in the query result is the offset+1 record that meets the query criteria.
  --sys_tags.[N].key
    optional    string    body    Key.
    Key of the system tag, which is obtained from the whitelist and cannot be defined randomly.
    Currently, only the **_sys_enterprise_project_id** field is supported, and the corresponding **value** is the enterprise project ID.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    List of values.
    Currently, only the enterprise project ID is used. The default enterprise project ID is **0**.
  --tags.[N].key
    optional    string    body    Key.
    
     It contains a maximum of 127 Unicode characters.
    
     A tag key cannot be an empty string.
    
     Spaces before and after a key will be deprecated.
  --tags.[N].values.[N]
    optional    array<string>    body    List of values.
    
     The list can contain up to 10 values.
    
     A tag value contains up to 255 Unicode characters. Spaces before and after a key will be deprecated.
    
     Values in this list must be unique.
    
     Values in this list are in an OR relationship.
    
     This list can be empty and each value can be an empty character string.
    
     If this list is left blank, it indicates that all values are included.
     The asterisk (*) is a reserved character in the system. If the value starts with *, it indicates that fuzzy match is performed based on the value following *. The value cannot contain only asterisks.
  --tags_any.[N].key
    optional    string    body    Key.
    
     It contains a maximum of 127 Unicode characters.
    
     A tag key cannot be an empty string.
    
     Spaces before and after a key will be deprecated.
  --tags_any.[N].values.[N]
    optional    array<string>    body    List of values.
    
     The list can contain up to 10 values.
    
     A tag value contains up to 255 Unicode characters. Spaces before and after a key will be deprecated.
    
     Values in this list must be unique.
    
     Values in this list are in an OR relationship.
    
     This list can be empty and each value can be an empty character string.
    
     If this list is left blank, it indicates that all values are included.
     The asterisk (*) is a reserved character in the system. If the value starts with *, it indicates that fuzzy match is performed based on the value following *. The value cannot contain only asterisks.
  --without_any_tag
    optional    boolean    body    If this parameter is set to **true**, all resources without tags are queried. In this case, the **tag**, **not_tags**, **tags_any**, and **not_tags_any** fields are ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ShowVaultResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ShowVaultResourceInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "cloud_type": "public",
    "limit": "string",
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "object_type": "server",
    "offset": "string",
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ShowVaultResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_detail.vault.billing.allocated
    integer    Allocated capacity, in MB.
  resources.[N].resource_detail.vault.billing.charging_mode
    string    Creation mode
  resources.[N].resource_detail.vault.billing.cloud_type
    string    [Cloud type, which can be **public** or **hybrid**](tag: hws, hws_hk, ctc)
     [Cloud platform](tag: fcs_vm, cmcc)
     [Cloud type, which is **public**](tag:dt,ocb,tlf,sbc,g42,tm,hk-g42)
  resources.[N].resource_detail.vault.billing.consistent_level
    string    [Backup specifications, which can be **crash_consistent** (crash consistent backup) or **app_consistent** (application consistency backup)](tag:hws,hws_hk,fcs_vm,ctc,g42,hk-g42)
     [Backup specifications. The value is **crash_consistent** by default (crash consistent backup).](tag:dt,ocb,tlf,sbc,tm)
  resources.[N].resource_detail.vault.billing.object_type
    string    [Object type, which can be **server**, **disk**, **turbo**, **workspace**, **vmware**, **rds**, or **file**](tag:hws,hws_hk)
    [Object type, which can be **server**, **disk**, **turbo** or **workspace**](tag:dt,ctc,fcs_vm,ocb,g42,hk-g42,sbc,tm)
    
    [Object type, which can be **server** or **disk**](tag:tlf)
  resources.[N].resource_detail.vault.billing.order_id
    string    Order ID
  resources.[N].resource_detail.vault.billing.product_id
    string    Product ID
  resources.[N].resource_detail.vault.billing.protect_type
    string    [Protection type, which can be **backup** or **replication**](tag:hws,hws_hk,ocb,ctc)
     [Protection type, which is **backup**](tag:tlf,tm,cmcc,fcs_vm,g42,dt,hk-g42,sbc)
  resources.[N].resource_detail.vault.billing.size
    integer    Capacity, in GB
  resources.[N].resource_detail.vault.billing.spec_code
    string    Specification code, which can be **vault.backup.server.normal** (server vault), **vault.backup.volume.normal** (disk vault), or **vault.backup.turbo.normal** (file system vault)
  resources.[N].resource_detail.vault.billing.status
    string    Vault status
  resources.[N].resource_detail.vault.billing.storage_unit
    string    Name of the bucket for the vault
  resources.[N].resource_detail.vault.billing.used
    integer    Used capacity, in MB.
  resources.[N].resource_detail.vault.billing.frozen_scene
    string    Scenario when an account is frozen
  resources.[N].resource_detail.vault.billing.is_multi_az
    boolean    Multi-AZ attribute of a vault
  resources.[N].resource_detail.vault.description
    string    User-defined vault description
  resources.[N].resource_detail.vault.id
    string    Vault ID
  resources.[N].resource_detail.vault.name
    string    Vault name
  resources.[N].resource_detail.vault.project_id
    string    Project ID
  resources.[N].resource_detail.vault.provider_id
    string    ID of the vault resource type
  resources.[N].resource_detail.vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  resources.[N].resource_detail.vault.resources.[N].extra_info.include_volumes.[N].id
    string    EVS disk ID. Only UUID is supported.
  resources.[N].resource_detail.vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    OS type
  resources.[N].resource_detail.vault.resources.[N].id
    string    ID of the resource to be backed up
  resources.[N].resource_detail.vault.resources.[N].name
    string    Name of the resource to be backed up
  resources.[N].resource_detail.vault.resources.[N].protect_status
    string    Protection status
  resources.[N].resource_detail.vault.resources.[N].size
    integer    Allocated capacity for the associated resources, in GB
  resources.[N].resource_detail.vault.resources.[N].type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,g42,hk-g42,sbc)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  resources.[N].resource_detail.vault.resources.[N].backup_size
    integer    Backup size
  resources.[N].resource_detail.vault.resources.[N].backup_count
    integer    Number of backups
  resources.[N].resource_detail.vault.tags.[N].key
    string    Key
     It consists of up to 36 characters.
     It cannot be an empty string.
     Spaces before and after a key will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  resources.[N].resource_detail.vault.tags.[N].value
    string    Value
     It is mandatory when a tag is added and optional when a tag is deleted.
     It consists of up to 43 characters.
     It can be an empty string.
     Spaces before and after a value will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, underscores, and periods.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  resources.[N].resource_detail.vault.enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
  resources.[N].resource_detail.vault.auto_bind
    boolean    Indicates whether automatic association is enabled. Its default value is **false** (not enabled).
  resources.[N].resource_detail.vault.bind_rules.tags.[N].key
    string    The key cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\\,|/
    [The key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  resources.[N].resource_detail.vault.bind_rules.tags.[N].value
    string    The value cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\,|/
    
    [The value can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  resources.[N].resource_detail.vault.user_id
    string    User ID
  resources.[N].resource_detail.vault.created_at
    string    Creation time, for example, **2020-02-05T10:38:34.209782**
  resources.[N].resource_detail.vault.auto_expand
    boolean    [Whether to enable auto capacity expansion for the vault. Only pay-per-use vaults support this function.](tag:hws,hws_hk)
     [Whether to enable auto capacity expansion for the vault.](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,tm)
  resources.[N].resource_detail.vault.smn_notify
    boolean    Exception notification function
  resources.[N].resource_detail.vault.threshold
    integer    Vault capacity threshold. If the vault capacity usage exceeds this threshold, an exception notification is sent.
  resources.[N].resource_detail.vault.sys_lock_source_service
    string    Identifies the SMB service.
  resources.[N].resource_detail.vault.locked
    boolean    Whether the vault is locked. A locked vault cannot be unlocked.
  resources.[N].resource_detail.vault.availability_zone
    string    Availability zone of the vault. The value can contain a maximum of 32 characters.
  resources.[N].tags.[N].key
    string    Key
     It consists of up to 36 characters.
     It cannot be an empty string.
     Spaces before and after a key will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  resources.[N].tags.[N].value
    string    Value
     It is mandatory when a tag is added and optional when a tag is deleted.
     It consists of up to 43 characters.
     It can be an empty string.
     Spaces before and after a value will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, underscores, and periods.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  resources.[N].resource_name
    string    Resource name
  resources.[N].sys_tags.[N].key
    string    Key.
    Key of the system tag, which is obtained from the whitelist and cannot be defined randomly.
    Currently, only the **_sys_enterprise_project_id** field is supported, and the corresponding **value** indicates the enterprise project ID.
  resources.[N].sys_tags.[N].value
    string    Value Currently, only the enterprise project ID is used. The default enterprise project ID is **0**.
  total_count
    integer    Total number of matched resources
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {
        "vault": {
          "auto_bind": false,
          "auto_expand": false,
          "billing": {
            "allocated": 0,
            "charging_mode": "pre_paid",
            "cloud_type": "public",
            "consistent_level": "crash_consistent",
            "frozen_scene": null,
            "is_multi_az": false,
            "object_type": "server",
            "order_id": "CS23042116192E6CZ",
            "partner_bp_id": null,
            "product_id": "00301-231151-0--0",
            "protect_type": "backup",
            "size": 100,
            "spec_code": "vault.backup.server.normal",
            "status": "available",
            "storage_unit": null,
            "used": 0
          },
          "bind_rules": {},
          "created_at": "2023-04-21T08:20:43.021936",
          "description": null,
          "enterprise_project_id": "0",
          "id": "e54f7854-8de8-4f98-acf1-65f330bfe877",
          "name": "vault-7698-api-test",
          "project_id": "667230ba418f48f1996329f174693053",
          "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
          "resources": [],
          "smn_notify": true,
          "tags": [],
          "threshold": 80,
          "user_id": "0ae13f012b80d2d81f11c0129285d34b"
        }
      },
      "resource_id": "e54f7854-8de8-4f98-acf1-65f330bfe877",
      "resource_name": "vault-7698-api-test",
      "tags": []
    }
  ],
  "total_count": 7
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

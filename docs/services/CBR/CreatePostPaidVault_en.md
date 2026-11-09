# CreatePostPaidVault

This API is used to create a yearly/monthly vault in a combined purchase. It is an internal API.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault.billing.charging_mode
    required    string    body    Billing mode. Only **pre_paid** is available, indicating yearly/monthly billing.
  --vault.billing.consistent_level
    required    string    body    [Vault specifications. app_consistent: application consistency; crash_consistent: crash consistency Default value: N/A] (tag:hws,hws_hk,fcs_vm,ctc,tm,g42,hk_g42) 
    [Vault specifications. crash_consistent: crash consistency. Default value: N/A] (tag:dt,ocb,tlf,sbc,hcso_dt)
  --vault.billing.object_type
    required    string    body    [Object type. The value can be **server**, **disk**, **turbo**, **workspace**, **vmware**, **rds**, or **file**. server: cloud server; disk: EVS disk; turbo: file system; workspace: Workspace; vmware: VMware; rds: RDS; file: file] (tag:hws,hws_hk) 
    [Object type. The value can be **server**, **disk**, or **turbo**. server: cloud server; disk: EVS disk; turbo: file system] (tag:ctc,fcs_vm,ocb,hk_g42,sbc,hws_ocb) 
    [Object type. The value can be **server** or **disk**. server: cloud server; disk: EVS disk] (tag:dt,tlf,tm,cmcc,hcso_dt) 
    [Object type. The value can be **server**, **disk**, **turbo**, or **workspace**. server: cloud server, disk: EVS disk, turbo: file system, workspace: Workspace] (tag:g42)
  --vault.billing.period_num
    required    integer    body    Subscription term. This parameter is mandatory only when **charging_mode** is **pre_paid**. Default value: N/A; 
    Range: [1-9]
  --vault.billing.period_type
    required    string    body    The unit of the subscription term. This parameter is mandatory only when **charging_mode** is **pre_paid**. Default value: N/A 
    The value can be: 
    - **month**: monthly subscription 
    - **year**: yearly subscription
  --vault.billing.protect_type
    required    string    body    Protection type. Default value: N/A. The value can be: 
    [backup or replication](tag:hws,hws_hk,ocb,hws_ocb) 
    [backup](tag:tlf,tm,cmcc,fcs_vm,g42,dt,hk_g42,sbc,hcso_dt)
  --vault.billing.size
    required    integer    body    Resource capacity, in GB. **Value Range**: 10-10485760 Default value: N/A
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
    optional    boolean    body    Whether to enable auto capacity expansion (supported for pay-per-use vaults only)
  --vault.backup_policy_id
    optional    string    body    Backup policy ID. The default value is **null**, indicating that automatic backup is not supported. 
    [For details about how to obtain the backup policy ID, see [Obtaining the Backup Policy ID](https://support.huaweicloud.com/en-us/api-cbr/ListPolicies.html).] (tag:hws) 
    [For details about how to obtain the backup policy ID, see [Obtaining a Backup Policy ID](https://support.huaweicloud.com/intl/en-us/api-cbr/ListPolicies.html).] (tag:hws_hk)
  --vault.billing.cloud_type
    optional    string    body    Cloud type. The default value is **public**. The following types are supported: 
    [public: public cloud; hybrid: hybrid cloud](tag:hws,hws_hk,ctc) 
    [public: public cloud](tag:dt,ocb,tlf,sbc,g42,tm,hk_g42)
  --vault.billing.console_url
    optional    string    body    Cloud service console URL. The URL used to switch to the cloud service console to view information after the subscription is complete. (This parameter is used only for manual payment.) Default value: N/A
  --vault.billing.is_auto_pay
    optional    boolean    body    Whether to automatically pay fees. The default value is false. 
    The options are as follows: 
    - true: The payment is automatically made after the order is placed. 
    - false: The payment is not automatically made after the order is placed.
  --vault.billing.is_auto_renew
    optional    boolean    body    Specifies whether to automatically renew the subscription upon expiration. The default value is **false**. 
    The options are as follows: 
    - true: The subscription is automatically renewed upon expiration. 
    - false: The subscription is not automatically renewed upon expiration.
  --vault.billing.is_double_az
    optional    boolean    body    Specifies whether the vault has the fusion bucket attribute, that is, whether the underlying backup is a fusion bucket backup. The default value is **false**. 
    The options are as follows: 
    - true: The vault has the fusion bucket attribute. 
    - false: The vault does not have the fusion bucket attribute.
  --vault.billing.is_multi_az
    optional    boolean    body    Specifies whether the vault has the multi-AZ attribute, that is, whether the underlying backup is a multi-AZ backup. The default value is **false**. 
    The options are as follows: 
    - true: The vault has the multi-AZ attribute. 
    - false: The vault does not have the multi-AZ attribute.
  --vault.billing.order_id
    optional    string    body    Order ID, which is optional for yearly/monthly subscriptions. Range: N/A; Default value: N/A
  --vault.billing.promotion_info
    optional    string    body    Promotion information, which is optional for yearly/monthly subscriptions. Range: N/A; Default value: N/A
  --vault.billing.purchase_mode
    optional    string    body    Purchase mode, which is optional for yearly/monthly subscriptions. Range: N/A; Default value: N/A
  --vault.bind_rules.tags.[N].key
    optional    string    body    The key cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\\,|/
    [The key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.bind_rules.tags.[N].value
    optional    string    body    The value cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\,|/
    
    [The value can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.cross_account
    optional    boolean    body    Specifies whether the vault is a cross-account replication vault. The default value is false. The value can be true only when a cross-account replication vault is created. 
    The options are as follows: 
    - false: The vault is not replicated across accounts. 
    - true: vault replication across accounts
  --vault.data_encryption.cmkid
    optional    string    body    Key ID of the vault. If the repository is not encrypted, the default value is None.
  --vault.data_encryption.encrypted_algorithm
    optional    string    body    Encryption algorithm type of the vault. If the repository is not encrypted, the default value is None.
  --vault.description
    optional    string    body    Vault description. Range: [0, 255] Default value: N/A
  --vault.enterprise_project_id
    optional    string    body    Enterprise project ID. Its default value is **0**.
    [For details, see [Obtaining an Enterprise Project ID](https://support.huaweicloud.com/en-us/usermanual-em/en-us_topic_0126101490.html).] (tag:hws) 
    [For details, see [Obtaining an Enterprise Project ID](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).] (tag:hws_hk)
  --vault.locked
    optional    boolean    body    Whether the vault is locked. A locked vault cannot be unlocked.
  --vault.name
    optional    string    body    Vault name
    
    Minimum length: 1 character
    
    Maximum length: 64 characters
  --vault.parameters.combined_order.combined_order_ecs_num
    optional    integer    body    Number of ECSs in the combined order. Maximum ECSs allowed in the current batch: 500
    
    Minimum value: 1
    
    Maximum value: 1000
  --vault.parameters.combined_order.combined_order_id
    optional    string    body    Combined order ID
  --vault.parameters.combined_order.combined_order_num
    optional    integer    body    Number of combined orders
    
    Minimum value: 1
    
    Maximum value: 1000
  --vault.resources.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  --vault.resources.[N].extra_info.include_volumes.[N].id
    optional    string    body    EVS disk ID. Only UUID is supported.
  --vault.resources.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    OS type
  --vault.resources.[N].name
    optional    string    body    Resource name
  --vault.smn_notify
    optional    boolean    body    Whether to enable notifications when the vault's used capacity reaches the threshold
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
    optional    integer    body    Vault's capacity threshold, in percentage
    
    Minimum value: 1
    
    Maximum value: 100
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR CreatePostPaidVault --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR CreatePostPaidVault --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vault": {
      "auto_bind": true,
      "auto_expand": true,
      "backup_policy_id": "string",
      "billing": {
        "charging_mode": "string",
        "cloud_type": "string",
        "consistent_level": "string",
        "console_url": "string",
        "is_auto_pay": true,
        "is_auto_renew": true,
        "is_double_az": true,
        "is_multi_az": true,
        "object_type": "string",
        "order_id": "string",
        "period_num": 0,
        "period_type": "year",
        "promotion_info": "string",
        "protect_type": "string",
        "purchase_mode": "string",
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
      "cross_account": true,
      "data_encryption": {
        "cmkid": "string",
        "encrypted_algorithm": "string"
      },
      "description": "string",
      "enterprise_project_id": "string",
      "locked": true,
      "name": "string",
      "parameters": {
        "combined_order": {
          "combined_order_ecs_num": 0,
          "combined_order_id": "string",
          "combined_order_num": 0
        }
      },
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
hcloud CBR CreatePostPaidVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  orders.[N].cloudServiceId
    string    Cloud service ID
  orders.[N].orderId
    string    Order ID
  orders.[N].subscribeResult
    integer    Subscription result. **1**: succeeded; **0**: Failed
  orders.[N].resourceId
    string    ID of a pre-generated yearly/monthly resource
  retCode
    integer    Result code
    **0**: success
  errText
    string    Creation results
  error_code
    string    Error code
    **0**: no error
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errText": "success",
  "error_code": "0",
  "orders": [
    {
      "cloudServiceId": "cbr",
      "orderId": "CS2303030941NJJIW",
      "resourceId": "ef3bf6bb-1ffb-46c0-8b23-f935ded5024a",
      "subscribeResult": 1
    }
  ],
  "retCode": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

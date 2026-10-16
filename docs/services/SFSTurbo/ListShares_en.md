# ListShares

This API is used to obtain the file system list.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the maximum number of returned file systems. If this parameter is not specified, the default value 1000 is used.
  --offset
    optional    integer    query    Sets the offset of the returned file system.
```

## Examples

```bash
hcloud SFSTurbo ListShares --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  shares.[N].action_progress.CREATING
    string    File system creation progress
  shares.[N].version
    string    Version of the SFS Turbo file system
  shares.[N].avail_capacity
    string    Available capacity of the SFS Turbo file system, in GB
  shares.[N].availability_zone
    string    Code of the AZ where the SFS Turbo file system resides
  shares.[N].az_name
    string    Name of the AZ where the SFS Turbo file system resides
  shares.[N].created_at
    string    Time when the file system was created. UTC time, for example: 2018-11-19T04:02:03
  shares.[N].crypt_key_id
    string    ID of the encryption key specified by the user. This parameter is not returned for non-encrypted file systems.
  shares.[N].expand_type
    string    For an Enhanced file system, **bandwidth** is returned. For a 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, or 20 MB/s/TiB file system, **hpc** is returned. For other types of file systems, this field is not returned.
  shares.[N].export_location
    string    Location where the SFS Turbo file system is mounted For example, 192.168.0.90:/. If the file system is being created, this parameter is not returned.
  shares.[N].id
    string    ID of the SFS Turbo file system
  shares.[N].name
    string    Name of the SFS Turbo file system specified during creation
  shares.[N].pay_model
    string    Billing mode of the SFS Turbo file system. Value **0** indicates pay-per-use, and **1** indicates yearly/monthly subscription. If the file system is being created, this field is not returned.
  shares.[N].region
    string    Region where the SFS Turbo file system resides
  shares.[N].security_group_id
    string    ID of the security group specified by the user
  shares.[N].share_proto
    string    The protocol used by the SFS Turbo file system. The value can be **NFS** or **CIFS**.
  shares.[N].share_type
    string    Storage class of the SFS Turbo file system. Valid values are **STANDARD** and **PERFORMANCE**.
  shares.[N].size
    string    Total capacity of the SFS Turbo file system, in GB
  shares.[N].status
    string    SFS Turbo file system status. The value can be as follows: **100** (creating), **200** (available), **303** (creation failed), and **800** (frozen)
  shares.[N].sub_status
    string    Sub-status of the SFS Turbo file system. The value can be as follows: This field is not returned if no modification is made to the file system.
    **121** (expanding capacity), **132** (changing security group), **137** (adding authorized VPC), **138** (removing authorized VPC), *150** (adding storage backend), **151** (removing storage backend)
    **221** (expansion succeeded), **232** (security group changed), **237** (authorized VPC added), **238** (authorized VPC removed), **250** (storage backend added), *251** (storage backend removed)
    **321** (expansion failed), **332** (changing security group failed), **337** (adding authorized VPC failed), **338** (removing authorized VPC failed), **350** (adding storage backend failed), **351** (removing storage backend failed)
  shares.[N].subnet_id
    string    ID of the subnet specified by the user
  shares.[N].vpc_id
    string    ID of the VPC specified by the user
  shares.[N].enterprise_project_id
    string    ID of the enterprise project to which the SFS Turbo file system is added
  shares.[N].tags.[N].key
    string    Tag key.
    
    It can contain a maximum of 128 characters.
    
    It cannot be left empty and cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  shares.[N].tags.[N].value
    string    Tag value.
    
    Each tag value can contain a maximum of 255 characters and can be an empty string.
    
    It cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  shares.[N].optional_endpoint
    string    Alternative IP addresses that can be used for mounting. This field is not returned for previous-generation file systems.
  shares.[N].hpc_bw
    string    File system bandwidth.
    - "20M": 20 MB/s/TiB
    - "40M": 40 MB/s/TiB
    - "125M": 125 MB/s/TiB
    - "250M": 250 MB/s/TiB
    - "500M": 500 MB/s/TiB
    - "1000M": 1,000 MB/s/TiB
    - "2G", "4G", "8G", "16G", "24G", "32G", or "48G": bandwidth of an HPC cache file system
  shares.[N].instanceId
    string    Node ID of the file system type. This is a reserved field.
  shares.[N].instanceType
    string    Node type of the file system type. This is a reserved field.
  shares.[N].statusDetail
    string    Request ID of the file system. This is a reserved field.
  shares.[N].features.backup.is_support
    boolean    Whether the file system supports this feature.
  shares.[N].features.backup.message
    string    Message about whether the file system supports this feature.
  shares.[N].features.backup.msg_code
    string    Code of the message about whether the file system supports this feature.
  count
    integer    Number of SFS Turbo file systems
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "shares": [
    {
      "action_progress": {
        "CREATING": "string"
      },
      "avail_capacity": "string",
      "availability_zone": "string",
      "az_name": "string",
      "created_at": "string",
      "crypt_key_id": "string",
      "enterprise_project_id": "string",
      "expand_type": "string",
      "export_location": "string",
      "features": {
        "backup": {
          "is_support": true,
          "message": "string",
          "msg_code": "string"
        }
      },
      "hpc_bw": "string",
      "id": "string",
      "instanceId": "string",
      "instanceType": "string",
      "name": "string",
      "optional_endpoint": "string",
      "pay_model": "0",
      "region": "string",
      "security_group_id": "string",
      "share_proto": "string",
      "share_type": "string",
      "size": "string",
      "status": "string",
      "statusDetail": "string",
      "sub_status": "string",
      "subnet_id": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "version": "string",
      "vpc_id": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

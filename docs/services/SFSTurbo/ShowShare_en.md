# ShowShare

This API is used to query details about an SFS Turbo file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
```

## Examples

```bash
hcloud SFSTurbo ShowShare --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  action_progress.CREATING
    string    File system creation progress
  version
    string    Version of the SFS Turbo file system
  avail_capacity
    string    Available capacity of the SFS Turbo file system, in GB
  availability_zone
    string    Code of the AZ where the SFS Turbo file system resides
  az_name
    string    Name of the AZ where the SFS Turbo file system resides
  created_at
    string    Time when the file system was created. UTC time, for example: 2018-11-19T04:02:03
  crypt_key_id
    string    ID of the encryption key specified by the user. This parameter is not returned for non-encrypted file systems.
  expand_type
    string    For an Enhanced file system, **bandwidth** is returned. For a 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, or 20 MB/s/TiB file system, **hpc** is returned. For other types of file systems, this field is not returned.
  export_location
    string    Location where the SFS Turbo file system is mounted For example, 192.168.0.90:/. If the file system is being created, this parameter is not returned.
  id
    string    ID of the SFS Turbo file system
  name
    string    Name of the SFS Turbo file system specified during creation
  pay_model
    string    Billing mode of the SFS Turbo file system. Value **0** indicates pay-per-use, and **1** indicates yearly/monthly subscription. If the file system is being created, this field is not returned.
  region
    string    Region where the SFS Turbo file system resides
  security_group_id
    string    ID of the security group specified by the user
  share_proto
    string    The protocol used by the SFS Turbo file system. The value can be **NFS** or **CIFS**.
  share_type
    string    Storage class of the SFS Turbo file system. Valid values are **STANDARD** and **PERFORMANCE**.
  size
    string    Total capacity of the SFS Turbo file system, in GB
  status
    string    SFS Turbo file system status. The value can be as follows: **100** (creating), **200** (available), **303** (creation failed), and **800** (frozen)
  sub_status
    string    Sub-status of the SFS Turbo file system. The value can be as follows: This field is not returned if no modification is made to the file system.
    **121** (expanding capacity), **132** (changing security group), **137** (adding authorized VPC), **138** (removing authorized VPC), *150** (adding storage backend), **151** (removing storage backend)
    **221** (expansion succeeded), **232** (security group changed), **237** (authorized VPC added), **238** (authorized VPC removed), **250** (storage backend added), *251** (storage backend removed)
    **321** (expansion failed), **332** (changing security group failed), **337** (adding authorized VPC failed), **338** (removing authorized VPC failed), **350** (adding storage backend failed), **351** (removing storage backend failed)
  subnet_id
    string    ID of the subnet specified by the user
  vpc_id
    string    ID of the VPC specified by the user
  enterprise_project_id
    string    ID of the enterprise project to which the SFS Turbo file system is added
  tags.[N].key
    string    Tag key.
    
    It can contain a maximum of 128 characters.
    
    It cannot be left empty and cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  tags.[N].value
    string    Tag value.
    
    Each tag value can contain a maximum of 255 characters and can be an empty string.
    
    It cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  optional_endpoint
    string    Alternative IP addresses that can be used for mounting. This field is not returned for previous-generation file systems.
  hpc_bw
    string    File system bandwidth.
    - "20M": 20 MB/s/TiB
    - "40M": 40 MB/s/TiB
    - "125M": 125 MB/s/TiB
    - "250M": 250 MB/s/TiB
    - "500M": 500 MB/s/TiB
    - "1000M": 1,000 MB/s/TiB
    - "2G", "4G", "8G", "16G", "24G", "32G", or "48G": bandwidth of an HPC cache file system
  instanceId
    string    Node ID of the file system type. This is a reserved field.
  instanceType
    string    Node type of the file system type. This is a reserved field.
  statusDetail
    string    Request ID of the file system. This is a reserved field.
  features.backup.is_support
    boolean    Whether the file system supports this feature.
  features.backup.message
    string    Message about whether the file system supports this feature.
  features.backup.msg_code
    string    Code of the message about whether the file system supports this feature.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action_progress": {},
  "avail_capacity": "600.00",
  "availability_zone": "example",
  "az_name": "example",
  "created_at": "2018-11-19T04:02:03",
  "export_location": "192.168.xx.xx:/",
  "id": "8fba8253-c914-439d-ae8b-d5c89d0bf5e8",
  "name": "sfs-turbo-8468",
  "pay_model": "0",
  "region": "example",
  "security_group_id": "50586458-aec9-442c-bb13-e08ddc6f1b7a",
  "share_proto": "NFS",
  "share_type": "STANDARD",
  "size": "600.00",
  "status": "200",
  "sub_status": "221",
  "subnet_id": "86fc01ea-8ec8-409d-ba7a-e0ea16d4fd97",
  "version": "1.0.0",
  "vpc_id": "b24e39e1-bc0c-475b-ae0c-aef9cf240af3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

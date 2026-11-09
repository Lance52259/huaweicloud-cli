# CreateShare

This API is used to create a file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/shares`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share.availability_zone
    required    string    body    Code of the AZ where the file system resides
  --share.name
    required    string    body    Name of the SFS Turbo file system. The name contains 4 to 64 characters and must start with a letter. It can contain letters (case insensitive), digits, hyphens (-), and underscores (_), and cannot contain other special characters.
  --share.security_group_id
    required    string    body    Security group ID of a tenant in a region
  --share.share_proto
    required    string    body    - Network File System (NFS) is a distributed file system protocol that allows different computers and OSs to share data over a network. You are advised to use NFS file systems with Linux servers.
    - Common Internet File System (CIFS) is a protocol used for network file sharing. CIFS is a dialect of the SMB protocol, meaning that it is a specific implementation or variation of the SMB protocol. CIFS is also a public or open version of the SMB protocol. It allows applications to access files on computers over the Internet and request for file services. Using CIFS, network files can be shared between Windows hosts. CIFS file systems cannot be mounted to Linux servers. You are advised to use CIFS file systems with Windows servers.
  --share.share_type
    required    string    body    File system type. Valid values are **STANDARD** and **PERFORMANCE**. This field is not returned when the file system is being created.
    
    - For a previous-generation SFS Turbo file system, specify **STANDARD** for a Standard or Standard-Enhanced file system, and **PERFORMANCE** for a Performance or Performance-Enhanced file system.
    
    - For a 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, or 20 MB/s/TiB file system, this field is not verified. Specify either **STANDARD** or **PERFORMANCE**.
    
    - For an HPC cache file system, this field is not verified. Specify either **STANDARD** or **PERFORMANCE**.
  --share.size
    required    integer    body    - For a previous-generation SFS Turbo file system, the capacity ranges from **500** to **32768**, in GiB.
    
    - For a previous-generation SFS Turbo file system with **expand_type="bandwidth"** configured under **metadata**, the capacity ranges from **10240** to **3276800**, in GiB.
    
    - For a 20 MB/s/TiB file system with **expand_type="hpc"** and **hpc_bw="20M"** configured under **metadata**, the capacity ranges from **3686** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, specify 3686 GiB for a 3.6 TiB file system, 4915 GiB for a 4.8 TiB file system, and 8601 GiB for a 8.4 TiB file system.
    
    - For a 40 MB/s/TiB file system with **expand_type="hpc"** and **hpc_bw="40M"** configured under **metadata**, the capacity ranges from **1228** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, specify 3686 GiB for a 3.6 TiB file system, 4915 GiB for a 4.8 TiB file system, and 8601 GiB for a 8.4 TiB file system.
    
    - For a 125 MB/s/TiB file system with **expand_type="hpc"** and **hpc_bw="125M"** configured under **metadata**, the capacity ranges from **1228** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, specify 3686 GiB for a 3.6 TiB file system, 4915 GiB for a 4.8 TiB file system, and 8601 GiB for a 8.4 TiB file system.
    
    - For a 250 MB/s/TiB file system with **expand_type="hpc"** and **hpc_bw="250M"** configured under **metadata**, the capacity ranges from **1228** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, specify 3686 GiB for a 3.6 TiB file system, 4915 GiB for a 4.8 TiB file system, and 8601 GiB for a 8.4 TiB file system.
    
    - For a 500 MB/s/TiB file system with **expand_type="hpc"** and **hpc_bw="500M"** configured under **metadata**, the capacity ranges from **1228** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, specify 3686 GiB for a 3.6 TiB file system, 4915 GiB for a 4.8 TiB file system, and 8601 GiB for a 8.4 TiB file system.
    
    - For a 1,000 MB/s/TiB file system with **expand_type="hpc"** and **hpc_bw="1000M"** configured under **metadata**, the capacity ranges from **1228** to **1048576** (in GiB) and must be a multiple of 1.2 TiB. The desired capacity must be converted to GiB and rounded down to the nearest integer. For example, specify 3686 GiB for a 3.6 TiB file system, 4915 GiB for a 4.8 TiB file system, and 8601 GiB for a 8.4 TiB file system.
    
    - For an HPC cache file system with **expand_type="hpc_cache"** configured under **metadata**, the capacity ranges from **4096** to **1048576**, in GiB. The expansion increment is 1 TiB. The minimum capacity varies depending on the bandwidth. For 2 GB/s bandwidth, the minimum capacity is 4 TiB, which is 4096 GiB. For 4 GB/s bandwidth, the minimum capacity is 8 TiB, which is 8192 GiB. For 8 GB/s bandwidth, the minimum capacity is 16 TiB, which is 16384 GiB.
  --share.subnet_id
    required    string    body    Subnet ID of a tenant in a VPC
  --share.vpc_id
    required    string    body    VPC ID of a tenant in a region
  --bss_param.is_auto_pay
    optional    integer    body    Whether to automatically pay for the order after it is created. The value can be **0** (does not pay automatically) or **1** (pays automatically).
  --bss_param.is_auto_renew
    optional    integer    body    Whether to enable automatic renewal. **0** disables auto-renewal. **1** enables auto-renewal.
  --bss_param.period_num
    optional    integer    body    Yearly/Monthly subscription terms
  --bss_param.period_type
    optional    integer    body    Yearly/Monthly subscription type. The value can be **2** (monthly subscription) or **3** (yearly subscription).
  --share.backup_id
    optional    string    body    Backup ID. This parameter is mandatory if you create a file system from a backup.
  --share.description
    optional    string    body    Description of the file system, which can contain 0 to 255 characters. This parameter is not supported by the current version.
  --share.enterprise_project_id
    optional    string    body    ID of the enterprise project to which the file system will be added
  --share.metadata.auto_create_security_group_rules
    optional    string    body    Whether to automatically create security group rules. **true** automatically creates security group rules. **false** does not automatically create security group rules. The default value is **true**.
  --share.metadata.crypt_key_id
    optional    string    body    ID of a KMS professional key. This parameter is used if you want to create an encrypted file system.
  --share.metadata.dedicated_flavor
    optional    string    body    VM flavor used for creating a dedicated file system
  --share.metadata.dedicated_storage_id
    optional    string    body    ID of the dedicated distributed storage used when creating a dedicated file system
  --share.metadata.expand_type
    optional    string    body    Extension type. This parameter is not returned when the file system is being created.
    
    This parameter is mandatory when you are creating an SFS Turbo HPC cache, 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, 20 MB/s/TiB, or Enhanced file system.
    
    - Specify **bandwidth** when you are creating a Standard-Enhanced or Performance-Enhanced file system.
    
    - Specify **hpc** when you are creating a 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, or 20 MB/s/TiB file system.
    
    - Specify **hpc_cache** when you are creating an HPC cache file system.
  --share.metadata.hpc_bw
    optional    string    body    File system bandwidth.
    
    This parameter is mandatory when you are creating an SFS Turbo HPC cache, 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, or 20 MB/s/TiB file system.
    
    Specify **20M** for a 20 MB/s/TiB file system, **40M** for a 40 MB/s/TiB file system, **125M** for a 125 MB/s/TiB file system, and **250M** for a 250 MB/s/TiB file system. Specify **500M** for a 500 MB/s/TiB file system and **1000M** for a 1,000 MB/s/TiB file system. Specify **2G**, **4G**, **8G**, **16G**, **24G**, **32G**, or **48G** for an HPC cache file system.
  --share.metadata.vault_id
    optional    string    body    The vault ID.
  --share.tags.[N].key
    optional    string    body    Tag key.
    
    It can contain a maximum of 128 characters.
    
    It cannot be left empty and cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
  --share.tags.[N].value
    optional    string    body    Tag value.
    
    Each tag value can contain a maximum of 255 characters and can be an empty string.
    
    It cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo CreateShare --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo CreateShare --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bss_param": {
      "is_auto_pay": 0,
      "is_auto_renew": 0,
      "period_num": 0,
      "period_type": 2
    },
    "share": {
      "availability_zone": "string",
      "backup_id": "string",
      "description": "string",
      "enterprise_project_id": "string",
      "metadata": {
        "auto_create_security_group_rules": "true",
        "crypt_key_id": "string",
        "dedicated_flavor": "string",
        "dedicated_storage_id": "string",
        "expand_type": "string",
        "hpc_bw": "string",
        "vault_id": "string"
      },
      "name": "string",
      "security_group_id": "string",
      "share_proto": "string",
      "share_type": "string",
      "size": 0,
      "subnet_id": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "vpc_id": "string"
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
hcloud SFSTurbo CreateShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    ID of the created SFS Turbo file system
  name
    string    Name of the created SFS Turbo file system
  status
    string    Status of the SFS Turbo file system
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "708c017c-54b5-429a-a098-7692e23fa518",
  "name": "sfs-turbo-test",
  "status": "100"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

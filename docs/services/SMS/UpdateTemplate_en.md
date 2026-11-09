# UpdateTemplate

This API is used to modify a template.

- Service: SMS (SMS)
- API Version: v3
- Request: `PUT /v3/vm/templates/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    The ID of the template to be modified.
  --template.availability_zone
    optional    string    body    The availability zone.
  --template.data_volume_type
    optional    string    body    Disk type of the data disk.
    Its value comes from EVS.
    Common types include **SAS** (serial attached SCSI), **SSD** (solid-state drive), and **SATA** (serial ATA). For details, see the description of the **volume_type** field in the response parameters in section "Querying Details About a Single EVS Disk" in the EIP API document.
  --template.disk.[N].device_use
    optional    string    body    The disk function.
  --template.disk.[N].disktype
    optional    string    body    Disk type, which is the same as the **volumetype** field. Its value comes from EVS.
    For details, see the description of the **volume_type** field in the response parameters in the section "Querying Details About a Single EVS Disk" in the EIP API document.
  --template.disk.[N].id
    optional    integer    body    The disk ID.
  --template.disk.[N].index
    optional    integer    body    The disk serial number, starting from 0.
  --template.disk.[N].name
    optional    string    body    The disk name.
  --template.disk.[N].size
    optional    integer    body    The disk size in GB.
  --template.flavor
    optional    string    body    The server flavor.
  --template.image_id
    optional    string    body    The ID of the image used to create target servers.
  --template.is_template
    optional    boolean    body    Indicates whether the template is general. If the template is associated with a task, the template is not a general template.
  --template.name
    optional    string    body    The template name.
    Only Chinese characters, underscores (_), hyphens (-), digits, and uppercase and lowercase letters are allowed.
  --template.nics.[N].cidr
    optional    string    body    The subnet gateway/mask.
  --template.nics.[N].id
    optional    string    body    The subnet ID. To let the system automatically create a subnet, set this parameter to **autoCreate**.
  --template.nics.[N].ip
    optional    string    body    The server IP address. If this parameter is not specified, the system will automatically assign an IP address.
  --template.nics.[N].name
    optional    string    body    The subnet name.
  --template.projectid
    optional    string    body    The project ID.
  --template.publicip.bandwidth_share_type
    optional    string    body    Bandwidth sharing type (long text, non-enumerated data, from EIP)
    For details about the type, see the description of the **bandwidth_share_type** field in **Response Message** in section "Querying an EIP" of the EIP API reference.
  --template.publicip.bandwidth_size
    optional    integer    body    The bandwidth size, in Mbit/s.
    The minimum increment for bandwidth adjustment varies depending on the bandwidth range.
    The minimum increment is 1 Mbit/s if the allowed bandwidth does not exceed 300 Mbit/s. The minimum increment is 50 Mbit/s if the allowed bandwidth ranges from 300 Mbit/s to 1,000 Mbit/s. The minimum increment is 500 Mbit/s if the allowed bandwidth exceeds 1,000 Mbit/s.
  --template.publicip.type
    optional    string    body    The EIP type. The default value is **5_bgp**.
    For details about the type, see the description of the **type** field in **Response Message** in section "Querying an EIP" of the EIP API reference.
  --template.region
    optional    string    body    The region.
  --template.security_groups.[N].id
    optional    string    body    Security group ID.
  --template.security_groups.[N].name
    optional    string    body    Security group name.
  --template.target_password
    optional    string    body    The target server password.
  --template.target_server_name
    optional    string    body    The name of the target server.
  --template.volumetype
    optional    string    body    Template name.
    The value can contain only letters, digits, underscores (_), and hyphens (-).
  --template.vpc.cidr
    optional    string    body    The VPC CIDR block. The default value is **192.168.0.0/16**.
  --template.vpc.id
    optional    string    body    The VPC ID. To let the system automatically create a VPC, set this parameter to **autoCreate**.
  --template.vpc.name
    optional    string    body    The VPC name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "template": {
      "availability_zone": "string",
      "data_volume_type": "string",
      "disk": [
        {
          "device_use": "string",
          "disktype": "string",
          "id": 0,
          "index": 0,
          "name": "string",
          "size": 0
        }
      ],
      "flavor": "string",
      "image_id": "string",
      "is_template": true,
      "name": "string",
      "nics": [
        {
          "cidr": "string",
          "id": "string",
          "ip": "string",
          "name": "string"
        }
      ],
      "projectid": "string",
      "publicip": {
        "bandwidth_share_type": "string",
        "bandwidth_size": 0,
        "type": "string"
      },
      "region": "string",
      "security_groups": [
        {
          "id": "string",
          "name": "string"
        }
      ],
      "target_password": "string",
      "target_server_name": "string",
      "volumetype": "string",
      "vpc": {
        "cidr": "string",
        "id": "string",
        "name": "string"
      }
    }
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The template was modified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

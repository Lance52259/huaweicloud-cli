# ShowTemplate

This API is used to query information about an ECS template with a specified ID.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/vm/templates/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    The ID of the template to be queried.
```

## Examples

```bash
hcloud SMS ShowTemplate --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  template.id
    string    The template ID.
  template.name
    string    The template name.
  template.is_template
    string    Indicates whether the template is general. If the template is associated with a task, the template is not a general template.
  template.region
    string    The region.
  template.projectid
    string    The project ID.
  template.target_server_name
    string    The name of the target server.
  template.availability_zone
    string    The availability zone.
  template.volumetype
    string    The data disk type.
    **SAS**: serial attached SCSI
    **SSD**: solid-state drive
    **SATA**: serial advanced technology attachment
  template.flavor
    string    The server flavor.
  template.vpc.id
    string    The VPC ID. To let the system automatically create a VPC, set this parameter to **autoCreate**.
  template.vpc.name
    string    The VPC name.
  template.vpc.cidr
    string    The VPC CIDR block. The default value is **192.168.0.0/16**.
  template.nics.[N].id
    string    The subnet ID. To let the system automatically create a subnet, set this parameter to **autoCreate**.
  template.nics.[N].name
    string    The subnet name.
  template.nics.[N].cidr
    string    The subnet gateway/mask.
  template.nics.[N].ip
    string    The server IP address. If this parameter is not specified, the system will automatically assign an IP address.
  template.security_groups.[N].id
    string    Security group ID.
  template.security_groups.[N].name
    string    Security group name.
  template.publicip.type
    string    The EIP type. The default value is **5_bgp**.
    For details about the type, see the description of the **type** field in **Response Message** in section "Querying an EIP" of the EIP API reference.
  template.publicip.bandwidth_size
    integer    The bandwidth size, in Mbit/s.
    The minimum increment for bandwidth adjustment varies depending on the bandwidth range.
    The minimum increment is 1 Mbit/s if the allowed bandwidth does not exceed 300 Mbit/s. The minimum increment is 50 Mbit/s if the allowed bandwidth ranges from 300 Mbit/s to 1,000 Mbit/s. The minimum increment is 500 Mbit/s if the allowed bandwidth exceeds 1,000 Mbit/s.
  template.publicip.bandwidth_share_type
    string    Bandwidth sharing type (long text, non-enumerated data, from EIP)
    For details about the type, see the description of the **bandwidth_share_type** field in **Response Message** in section "Querying an EIP" of the EIP API reference.
  template.disk.[N].id
    integer    The disk ID.
  template.disk.[N].index
    integer    The disk serial number, starting from 0.
  template.disk.[N].name
    string    The disk name.
  template.disk.[N].disktype
    string    Disk type, which is the same as the **volumetype** field. Its value comes from EVS.
    For details, see the description of the **volume_type** field in the response parameters in the section "Querying Details About a Single EVS Disk" in the EIP API document.
  template.disk.[N].size
    integer    The disk size in GB.
  template.disk.[N].device_use
    string    The disk function.
  template.data_volume_type
    string    The data disk type.
    **SAS**: serial attached SCSI
    **SSD**: solid-state drive
    **SATA**: serial advanced technology attachment
  template.target_password
    string    The target server password.
  template.image_id
    string    The ID of the selected image.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "template": {
    "availability_zone": "availability_zone",
    "disk": [
      {
        "disktype": "",
        "index": 0,
        "name": "system",
        "size": 40
      }
    ],
    "flavor": "s2.large.2",
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
    "image_id": "",
    "name": "test1025",
    "nics": [
      {
        "cidr": "192.168.0.0/24",
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": "",
        "name": "subnet-testcloud(192.168.0.0/24)"
      }
    ],
    "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
    "publicip": {
      "bandwidth_share_type": "PER",
      "bandwidth_size": 5,
      "type": "5_bgp"
    },
    "region": "region",
    "security_groups": [],
    "target_server_name": "",
    "volumetype": "",
    "vpc": {
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "name": "vpc-testcloud(192.168.0.0/16)"
    }
  }
}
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

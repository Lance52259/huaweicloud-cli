# ListTemplates

This API is used to list templates used for setting up target servers. You can use these templates for quick configuration.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/vm/templates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --availability_zone
    optional    string    query    The availability zone.
  --id
    optional    string    query    The template ID.
  --limit
    optional    integer    query    The page size. If this parameter is not transferred, the default value **50** is used.
  --name
    optional    string    query    The template name.
  --offset
    optional    integer    query    The offset for pagination. If this parameter is not transferred, the default value **0** is used.
  --region
    optional    string    query    Region ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS ListTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS ListTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "availability_zone": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "region": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The number of templates.
  templates.[N].id
    string    The template ID.
  templates.[N].name
    string    The template name.
  templates.[N].is_template
    string    Indicates whether the template is general. If the template is associated with a task, the template is not a general template.
  templates.[N].region
    string    The region.
  templates.[N].projectid
    string    The project ID.
  templates.[N].target_server_name
    string    The name of the target server.
  templates.[N].availability_zone
    string    The availability zone.
  templates.[N].volumetype
    string    The data disk type.
    **SAS**: serial attached SCSI
    **SSD**: solid-state drive
    **SATA**: serial advanced technology attachment
  templates.[N].flavor
    string    The server flavor.
  templates.[N].vpc.id
    string    The VPC ID. To let the system automatically create a VPC, set this parameter to **autoCreate**.
  templates.[N].vpc.name
    string    The VPC name.
  templates.[N].vpc.cidr
    string    The VPC CIDR block. The default value is **192.168.0.0/16**.
  templates.[N].nics.[N].id
    string    The subnet ID. To let the system automatically create a subnet, set this parameter to **autoCreate**.
  templates.[N].nics.[N].name
    string    The subnet name.
  templates.[N].nics.[N].cidr
    string    The subnet gateway/mask.
  templates.[N].nics.[N].ip
    string    The server IP address. If this parameter is not specified, the system will automatically assign an IP address.
  templates.[N].security_groups.[N].id
    string    Security group ID.
  templates.[N].security_groups.[N].name
    string    Security group name.
  templates.[N].publicip.type
    string    The EIP type. The default value is **5_bgp**.
    For details about the type, see the description of the **type** field in **Response Message** in section "Querying an EIP" of the EIP API reference.
  templates.[N].publicip.bandwidth_size
    integer    The bandwidth size, in Mbit/s.
    The minimum increment for bandwidth adjustment varies depending on the bandwidth range.
    The minimum increment is 1 Mbit/s if the allowed bandwidth does not exceed 300 Mbit/s. The minimum increment is 50 Mbit/s if the allowed bandwidth ranges from 300 Mbit/s to 1,000 Mbit/s. The minimum increment is 500 Mbit/s if the allowed bandwidth exceeds 1,000 Mbit/s.
  templates.[N].publicip.bandwidth_share_type
    string    Bandwidth sharing type (long text, non-enumerated data, from EIP)
    For details about the type, see the description of the **bandwidth_share_type** field in **Response Message** in section "Querying an EIP" of the EIP API reference.
  templates.[N].disk.[N].id
    integer    The disk ID.
  templates.[N].disk.[N].index
    integer    The disk serial number, starting from 0.
  templates.[N].disk.[N].name
    string    The disk name.
  templates.[N].disk.[N].disktype
    string    Disk type, which is the same as the **volumetype** field. Its value comes from EVS.
    For details, see the description of the **volume_type** field in the response parameters in the section "Querying Details About a Single EVS Disk" in the EIP API document.
  templates.[N].disk.[N].size
    integer    The disk size in GB.
  templates.[N].disk.[N].device_use
    string    The disk function.
  templates.[N].data_volume_type
    string    The data disk type.
    **SAS**: serial attached SCSI
    **SSD**: solid-state drive
    **SATA**: serial advanced technology attachment
  templates.[N].target_password
    string    The target server password.
  templates.[N].image_id
    string    The ID of the selected image.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 9,
  "templates": [
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test",
      "nics": [
        {
          "cidr": "192.168.1.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-dfdb(192.168.1.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "default(Inbound:tcp/8900,8899,3389,22; Outbound:--)"
        }
      ],
      "volumetype": "",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-dfdb"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s6.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test1",
      "nics": [
        {
          "cidr": "192.168.1.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-13d6(192.168.1.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "sms-1568190885(Inbound:tcp/8900,8899,3389; Outbound:--)"
        }
      ],
      "volumetype": "",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-13d6"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test2",
      "nics": [
        {
          "cidr": "192.168.0.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-testcloud(192.168.0.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-testcloud(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "fdff",
      "nics": [
        {
          "cidr": "192.168.5.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-cf42(192.168.5.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "sg-smt-test(Inbound:tcp/3389,8899,22,8900; Outbound:--)"
        }
      ],
      "volumetype": "",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-migration(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.medium.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test3",
      "nics": [],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "",
      "vpc": {}
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.small.1",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test_linux_childproj",
      "nics": [
        {
          "cidr": "192.168.0.0/16",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "sms-1567992646(192.168.0.0/16)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "sg-7e50(Inbound:tcp/8900,8899,3389,22; Outbound:--)"
        }
      ],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "sms-1567992634(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "12212",
      "nics": [
        {
          "cidr": "192.168.1.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-migration(192.168.1.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "SMT-Windows(Inbound:tcp/8443,8899,8900,22,3389;icmp; Outbound:--)"
        }
      ],
      "volumetype": "",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-migration(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.medium.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test4",
      "nics": [],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "SATA",
      "vpc": {}
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "dddd",
      "nics": [
        {
          "cidr": "192.168.0.0/16",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "sms-1566979244(192.168.0.0/16)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "sms-1566979232(192.168.0.0/16)"
      }
    }
  ]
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

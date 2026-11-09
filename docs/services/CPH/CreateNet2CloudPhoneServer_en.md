# CreateNet2CloudPhoneServer

This API is used to [create](tag:fcs)[purchase](tag:hws,hws_hk,cmcc,ctc) a cloud phone server. You can use existing VPCs to manage your cloud phone servers and reuse resources such as the shared bandwidth you have [created](tag:fcs)[purchased](tag:hws,hws_hk,cmcc,ctc).
- Your account must have the **CPH AgencyDependencyAccess** permissions.
- You must have sufficient server and network quotas. If the quota verification fails, the creation will fail.
[-Currently, only pay-per-use cloud phone servers are available.](tag:fcs)

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v2/{{project_id}}/cloud-phone/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --band_width.band_width_charge_mode
    required    integer    body    Specifies the billing mode of the cloud phone server bandwidth.
    
    - 0: bandwidth (charged by bandwidth)
    
    - 1: traffic (charged by traffic)
  --band_width.band_width_share_type
    required    integer    body    Specifies the bandwidth type of the cloud phone server.
    
    - 0: per, exclusive bandwidth
    - 1: whole, shared bandwidth
  --count
    required    integer    body    Number of cloud phone servers to be [created](tag:fcs)[purchased](tag:hws,hws_hk,cmcc,ctc). You can [create](tag:fcs)[purchase](tag:hws,hws_hk,cmcc,ctc) 10 servers at most.
  --extend_param.charging_mode
    required    integer    body    Billing mode.
    
    [- **0**: yearly/monthly] (tag:hws,hws_hk,cmcc,ctc)
    [- **1**: pay-per-use](tag:fcs)
  --extend_param.period_num
    required    integer    body    Number of subscription periods.
    If the subscription period is a month, the value ranges from 1 to 9.
    If the subscription period is a year, the value ranges from 1 to 10.
  --extend_param.period_type
    required    integer    body    Specifies the subscription period.
    - 2: month
    - 3: year
  --image_id
    required    string    body    Specifies the cloud phone image ID, which can contain a maximum of 32 bytes.
  --nics.[N].subnet_id
    required    string    body    Specifies the ID of the subnet you specified, which is the subnet where you will deploy your cloud phone server.
    
    The value must be the ID of the subnet created in the VPC (**tenant_vpc_id**) and in UUID format.
  --phone_model_name
    required    string    body    Specifies the cloud phone flavor, which contains a maximum of 64 bytes.
  --server_model_name
    required    string    body    Specifies the flavor of the cloud phone server. The flavor can contain a maximum of 64 bytes.
  --server_name
    required    string    body    Cloud phone server name.The value can contain a maximum of 60 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.A sequence number is added to the end of each server name automatically if servers are [created](tag:fcs)[purchased](tag:hws,hws_hk,cmcc,ctc) in a batch . For example, if this parameter is set to **server-1**, the name of each created cloud phone server is automatically suffixed with a number in sequence, like **server-1-0001**.
  --tenant_vpc_id
    required    string    body    Specifies the ID of the VPC you select for the cloud phone server to be created. The VPC ID is in UUID format.
  --availability_zone
    optional    string    body    Name of the AZ where the cloud phone server is to be created. [For example, the name for AZ 1 in the CN East-Shanghai1 region is **cn-east-3a**.](tag:hws,hws_hk,cmcc,ctc)
  --band_width.band_width_id
    optional    string    body    Specifies the ID of the bandwidth used by the cloud phone server. This parameter is mandatory when shared bandwidth is selected.
  --band_width.band_width_size
    optional    integer    body    Specifies the size of the bandwidth used by the cloud phone server. This parameter is mandatory when dedicated bandwidth is selected.
  --extend_param.enterprise_project_id
    optional    string    body    Specifies the enterprise project ID.
    If this parameter is not specified or is set to **0**, resources will be bound to the **default** enterprise project.
  --extend_param.is_auto_pay
    optional    integer    body    Specifies whether to automatically pay fees. By default, automatic payment is disabled.
    - 1: automatic payment
    - 0: no
  --extend_param.is_auto_renew
    optional    integer    body    Specifies whether auto renew is enabled. By default, auto renewal is disabled.
    - 1: automatic renewal
    - 0: no
  --keypair_name
    optional    string    body    Specifies the key pair name. The name can contain a maximum of 64 bytes and is used for logging in to the cloud phone through ADB.
  --nics.[N].ipv6_bandwidth.band_width_id
    optional    string    body    Specifies the ID of the shared bandwidth bound to the NIC IPv6 addresses.
  --nics.[N].ipv6_enable
    optional    boolean    body    Specifies whether the NIC supports IPv6 addresses.
    
    If this parameter is set to **true**, the NIC supports IPv6 addresses.
  --phone_count_per_ip
    optional    integer    body    Number of mobile phones that share a VIP. The default value is the number of mobile phones, indicating that all mobile phones share one VIP. The value ranges from 1 to the number of mobile phone specifications.
  --phone_data_volume.size
    optional    integer    body    Phone disk size, in GiB. The value ranges from 1 to 32768.
  --phone_data_volume.volume_type
    optional    string    body    Specifies the disk type. Only the following types are supported:
    - SSD
    - GPSSD
  --ports.[N].internet_accessible
    optional    string    body    Specifies whether **internet_accessible** is enabled. When **internet_accessible** is set to **true** (case insensitive), you can access cloud phones over this port from the Internet. Otherwise, you cannot access cloud phones over this port from the Internet.
  --ports.[N].listen_port
    optional    integer    body    Specifies the port number, which ranges from 10000 to 50000.
  --ports.[N].name
    optional    string    body    Specifies the application port name, which can contain a maximum of 16 bytes. The key service name cannot be **adb** or **vnc**.
  --property
    optional    string    body    Specifies the cloud phone property list, which is a JSON string. Only modifiable properties can be preset in this list. The value contains 1 to 8,192 characters.
  --public_ip.count
    optional    integer    body    Number of EIPs. The default value is 1. If no EIP is required, set this parameter to 0. The value ranges from 0 to the number of mobile phone IP addresses.
  --public_ip.eip.type
    optional    string    body    EIP type.
    - 5_telcom: China Telecom
    - 5_union: China Unicom
    - 5_bgp: dynamic BGP
    - 5_sbgp: static BGP
  --public_ip.ids.[N]
    optional    array<string>    body    Specifies the ID of the existing EIP selected for creating the cloud phone server. Only one existing EIP ID can be specified.
  --server_share_data_volume.size
    optional    integer    body    Specifies the shared storage size on the cloud phone server, in GiB. The value ranges from 10 GiB to 32,768 GiB.
  --server_share_data_volume.volume_type
    optional    string    body    Specifies the disk type. Only the following types are supported:
      - SSD
      - GPSSD
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH CreateNet2CloudPhoneServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH CreateNet2CloudPhoneServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "cn-east-3a",
    "band_width": {
      "band_width_charge_mode": 1,
      "band_width_id": "388a04fb-c039-42d2-91e4-077444003e25",
      "band_width_share_type": 0,
      "band_width_size": 100
    },
    "count": 1,
    "extend_param": {
      "charging_mode": 0,
      "enterprise_project_id": "0",
      "is_auto_pay": 0,
      "is_auto_renew": 0,
      "period_num": 1,
      "period_type": 2
    },
    "image_id": "20060220200717f201120a2300000e91",
    "keypair_name": "keypair",
    "nics": [
      {
        "ipv6_bandwidth": {
          "band_width_id": "388a04fb-c039-42d2-91e4-077444003e25"
        },
        "ipv6_enable": true,
        "subnet_id": "63d1b76c-eab0-45b0-904e-5d4c82259bfb"
      }
    ],
    "phone_count_per_ip": 1,
    "phone_data_volume": {
      "size": 1,
      "volume_type": "GPSSD"
    },
    "phone_model_name": "kg1.cp.c20.d64SSD.e1v1",
    "ports": [
      {
        "internet_accessible": "true",
        "listen_port": 0,
        "name": "string"
      }
    ],
    "property": "string",
    "public_ip": {
      "count": 1,
      "eip": {
        "type": "5_bgp"
      },
      "ids": [
        {}
      ]
    },
    "server_model_name": "physical.kg1.4xlarge.cp",
    "server_name": "cph-kertus-1110",
    "server_share_data_volume": {
      "size": 10,
      "volume_type": "GPSSD"
    },
    "tenant_vpc_id": "fca063f6-b942-42a8-9004-e5545f58d6a2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH CreateNet2CloudPhoneServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  order_id
    string    Specifies the order ID, which can contain a maximum of 64 bytes.
  product_id
    string    Specifies the product ID, which can contain a maximum of 64 bytes.
  server_ids.[N]
    array<string>    Specifies the server ID list.
  error_msg
    string    Specifies the error message returned for the task.
  error_code
    string    Specifies the task error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS1710111105S8IPB",
  "product_id": "00301-25217-0--0",
  "request_id": "1564567b8bab40f34711234cb80d8574",
  "server_ids": [
    "1234567b8bab40ffb711234cb80d0234",
    "1678567b8bab40f93711234cb80d0764"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

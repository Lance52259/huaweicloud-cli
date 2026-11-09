# CreateCloudPhoneSingleServer

This API is only used to create a server with an image. To create a server containing cloud phones and phone images, call the API for creating a cloud phone server.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v2.1/{{project_id}}/cloud-phone/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --count
    required    integer    body    Specifies the number of cloud phone BMSs to be purchased. A maximum of 10 BMSs can be purchased.
  --keypair_name
    required    string    body    Specifies the name of an existing key pair for logging in to the cloud phone BMS.
  --nics.[N].subnet_id
    required    string    body    Specifies the ID of the subnet where the cloud phone BMS is deployed. The value must be the ID of the subnet created in the VPC specified by **vpc_id** and in the format of the UUID.
  --order_param.charging_mode
    required    integer    body    Specifies the billing mode. **0** indicates the yearly/monthly billing mode.
  --order_param.period_num
    required    integer    body    Specifies the number of subscription periods. If the subscription period type is **month**, the value ranges from 1 to 9. If the subscription period type is **year**, the value ranges from 1 to 10.
  --order_param.period_type
    required    integer    body    Specifies the subscription period type.
    
    - **2**: month
    - **3**: year
  --public_ip.band_width.band_width_charge_mode
    required    integer    body    Specifies how the bandwidth used by the cloud phone server is billed.
    
    - **0**: bandwidth (billed by bandwidth)
    - **1**: traffic (billed by traffic)
  --public_ip.band_width.band_width_share_type
    required    integer    body    Specifies the bandwidth type of the cloud phone server. 
    
    - **0**: per, dedicated bandwidth
    - **1**: whole, shared bandwidth
  --server_model_name
    required    string    body    Specifies the name of the cloud phone BMS flavor.
  --server_name
    required    string    body    Specifies the name of the cloud phone BMS. The name can contain a maximum of 60 characters, including only letters, digits, underscores (_), and hyphens (-). If you purchase multiple cloud phone BMSs at a time, the system automatically adds a sequence number suffix to the end of each server name. For example, if you set **server_name** to **server-1**, the name of the first cloud phone BMS will be **server-1-0001**, and the name of the second one will be **server-1-0002**.
  --availability_zone
    optional    string    body    Name of the AZ where the cloud phone BMS is to be created. [For example, the name for AZ 1 in the CN East-Shanghai1 region is **cn-east-3a**.](tag:hws,hws_hk,cmcc,ctc)
  --data_volume.count
    optional    integer    body    Specifies the number of data disks. The default value is **1**.
  --data_volume.size
    optional    integer    body    Specifies the data disk size, in GiB. The value ranges from 1 GiB to 32,768 GiB.
  --data_volume.volume_type
    optional    string    body    Specifies the data disk type. Only the following types are supported: **SSD** and **GPSSD**
  --enterprise_project_id
    optional    string    body    Specifies the ID of the enterprise project. If this parameter is not specified or is set to **0**, resources will be bound to the default enterprise project.
  --image_id
    optional    string    body    Specifies the image ID of the cloud phone BMS, which can contain a maximum of 36 bytes. If this parameter is not specified, the default cloud phone BMS image is used.
  --nics.[N].ipv6_band_width_id
    optional    string    body    Specifies the ID of the shared bandwidth bound to an IPv6 address.
  --nics.[N].ipv6_enable
    optional    boolean    body    Specifies whether IPv6 is supported. By default, IPv6 is not supported. 
    
    - **false**: IPv6 is not supported. 
    - **true**: IPv6 is supported.
  --order_param.is_auto_pay
    optional    integer    body    Specifies whether automatic payment is enabled. By default, automatic payment is disabled. 
    
    - **0** indicates that automatic payment is disabled.
    - **1** indicates that automatic payment is enabled.
  --order_param.is_auto_renew
    optional    integer    body    Specifies whether auto-renewal is enabled. By default, auto-renewal is disabled. 
    
    - **0** indicates that auto-renewal is disabled.
    - **1** indicates that auto-renewal is enabled.
  --public_ip.band_width.band_width_id
    optional    string    body    Specifies the ID of the bandwidth used by the cloud phone server. This parameter is mandatory when shared bandwidth is selected.
  --public_ip.band_width.band_width_size
    optional    integer    body    Specifies the size of the bandwidth used by the cloud phone server. This parameter is mandatory when dedicated bandwidth is selected.
  --public_ip.count
    optional    integer    body    Specifies the number of EIPs. The default value is **0**. The value can be **0** or **1**.
  --public_ip.ids.[N]
    optional    array<string>    body    Specifies an existing EIP for creating a cloud phone BMS. Only one existing EIP ID can be specified. After an EIP is specified, the **count** and **type** fields in the **public_ip** structure do not take effect.
  --public_ip.type
    optional    string    body    Specifies the EIP type. The value can be **5_telcom** (China Telecom), **5_union** (China Unicom), **5_bgp** (Dynamic BGP), or **5_sbgp** (Static BGP).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH CreateCloudPhoneSingleServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH CreateCloudPhoneSingleServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "string",
    "count": 1,
    "data_volume": {
      "count": 0,
      "size": 0,
      "volume_type": "string"
    },
    "enterprise_project_id": "string",
    "image_id": "string",
    "keypair_name": "string",
    "nics": [
      {
        "ipv6_band_width_id": "string",
        "ipv6_enable": true,
        "subnet_id": "f1cbfc37-eb42-4357-a0ec-9e4f11950908"
      }
    ],
    "order_param": {
      "charging_mode": 0,
      "is_auto_pay": 0,
      "is_auto_renew": 0,
      "period_num": 1,
      "period_type": 2
    },
    "public_ip": {
      "band_width": {
        "band_width_charge_mode": 0,
        "band_width_id": "string",
        "band_width_share_type": 0,
        "band_width_size": 0
      },
      "count": 0,
      "ids": [
        {}
      ],
      "type": "string"
    },
    "server_model_name": "physical.kg1.4xlarge.cp",
    "server_name": "cph-kertus-1110"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH CreateCloudPhoneSingleServer --cli-profile=profileName --cli-jsonInput=request.json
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

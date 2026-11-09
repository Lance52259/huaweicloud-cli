# CreateDbEncryptInstancePeriod

Purchasing an Encrypted Database Instance in Yearly/Monthly Mode

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/db-encrypt/charge/period/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_nums
    required    integer    body    Asset Quantity
  --availability_zone
    required    string    body    AZ
  --charging_mode
    required    integer    body    Billing mode. The options are as follows:
  --cloud_service_type
    required    string    body    Service Type
  --deploy_mode
    required    string    body    Instance deployment mode. The default value is on cloud.
    - CLOUD: on the cloud
    - OUTSIDE: outside the cloud
  --enterprise_project_id
    required    string    body    Enterprise project ID
  --flavor_ref
    required    string    body    ECS flavor ID
  --hx_password
    required    string    body    The password for logging in to the management console.
  --image_business_type
    required    integer    body    Mirroring Service Type
  --is_auto_renew
    required    integer    body    Self-paid renewal
    - 1: automatic
    - 0: no
  --name
    required    string    body    Instance name
  --period_num
    required    integer    body    Number of subscription periods
  --period_type
    required    integer    body    Subscription period type.
  --subscription_num
    required    integer    body    Subscription quantity. Currently, only one device is supported.
  --vpc_id
    required    string    body    VPC ID
  --comment
    optional    string    body    Remarks.
  --composite_product_id
    optional    string    body    Package
  --discount_id
    optional    string    body    Discount ID.
  --nics.[N].ip_address
    optional    string    body    IP address. If this parameter is left blank or is set to an empty string, the IP address is automatically allocated.
  --nics.[N].subnet_id
    optional    string    body    Subnet ID
  --outside_ins_config.master_node_ip
    optional    string    body    Primary Node IP Address
  --outside_ins_config.slave_node_ip
    optional    string    body    Slave node IP address
  --outside_ins_config.virtual_ip
    optional    string    body    Virtual IP address
  --product_infos.[N].all_resource_names.[N]
    optional    array<string>    body    Names of all resources
  --product_infos.[N].cloud_service_type
    optional    string    body    Cloud Service Type
  --product_infos.[N].display_id
    optional    string    body    Display ID
  --product_infos.[N].product_id
    optional    string    body    Product ID
  --product_infos.[N].product_spec_desc
    optional    string    body    Specifies the description of product specifications.
  --product_infos.[N].resource_name
    optional    string    body    Resource name.
  --product_infos.[N].resource_spec_code
    optional    string    body    resource_spec
  --product_infos.[N].resource_type
    optional    string    body    Resource type.
    - hws.resource.type.dbss: database audit
  --promotion_activity_id
    optional    string    body    Promotion ID.
  --promotion_info
    optional    string    body    Discount information.
  --public_ip.eip.bandwidth.chargemode
    optional    string    body    Specifies the billing mode.
  --public_ip.eip.bandwidth.productid
    optional    string    body    Product ID corresponding to the bandwidth.
  --public_ip.eip.bandwidth.sharetype
    optional    string    body    Share type. Currently, only PER is supported.
  --public_ip.eip.bandwidth.size
    optional    integer    body    Bandwidth: 1-100 Mbit/s (pay-per-use); 1-300 Mbit/s (yearly/monthly)
  --public_ip.eip.ipproductid
    optional    string    body    IP Product ID
  --public_ip.eip.iptype
    optional    string    body    EIP Type
  --public_ip.id
    optional    string    body    IP Address ID
  --region_id
    optional    string    body    Region ID.
  --security_groups.[N].id
    optional    string    body    Security group ID.
  --tags.[N].key
    optional    string    body    Tag key
  --tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS CreateDbEncryptInstancePeriod --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS CreateDbEncryptInstancePeriod --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_nums": 1,
    "availability_zone": "az1",
    "charging_mode": 0,
    "cloud_service_type": "DBSS",
    "comment": "",
    "composite_product_id": "",
    "deploy_mode": "CLOUD",
    "discount_id": "",
    "enterprise_project_id": "062dffcf1880d41f2ff5c0139d9379af",
    "flavor_ref": "s6.xlage.4",
    "hx_password": "abc",
    "image_business_type": 1,
    "is_auto_renew": 0,
    "name": "testInstance",
    "nics": [
      {
        "ip_address": "",
        "subnet_id": "1094567c-e799-4e10-a680-143097064c09"
      }
    ],
    "outside_ins_config": {
      "master_node_ip": "192.168.2.3",
      "slave_node_ip": "192.168.2.4",
      "virtual_ip": "100.123.2.3"
    },
    "period_num": 1,
    "period_type": 1,
    "product_infos": [
      {
        "all_resource_names": [
          {}
        ],
        "cloud_service_type": "string",
        "display_id": "string",
        "product_id": "string",
        "product_spec_desc": "string",
        "resource_name": "string",
        "resource_spec_code": "string",
        "resource_type": "string"
      }
    ],
    "promotion_activity_id": "string",
    "promotion_info": "string",
    "public_ip": {
      "eip": {
        "bandwidth": {
          "chargemode": "string",
          "productid": "string",
          "sharetype": "string",
          "size": 0
        },
        "ipproductid": "string",
        "iptype": "string"
      },
      "id": "string"
    },
    "region_id": "string",
    "security_groups": [
      {
        "id": "string"
      }
    ],
    "subscription_num": 0,
    "tags": [
      {
        "key": "tagKey",
        "value": "value"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS CreateDbEncryptInstancePeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Return code
  description
    string    Description
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "0",
  "description": "Success",
  "order_id": "CS250825171489W7N"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

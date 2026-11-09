# CreateInstance

Creating a CBH Instance

- Service: CBH (CBH)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cbs/instance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    Name of the AZ where the CBH instance is located. (In active/standby mode, the AZ where the active instance locates is required.)
    
    For details, see "Obtaining AZs Where CBH Is Available."
  --charging_mode
    required    integer    body    Billing mode.
    - **0**: yearly/monthly billing mode.
  --instance_name
    required    string    body    CBH instance name. The requirements are as follows:
    
    The parameter value consists of 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
    
    Example: CBH-6b8e
  --network.security_groups.[N].id
    required    string    body    ID of the security group that the CBH instance belongs to. The value consists of letters, digits, and underscores (_).
  --network.subnet_id
    required    string    body    Subnet ID, which consists of letters, digits, and underscores (_).
  --network.vpc_id
    required    string    body    ID of the VPC to which the ECS belongs. The value is in UUID format.
    
    You can obtain the VPC ID from the management console or by following the instructions provided in "Querying VPCs" in *Virtual Private Cloud API Reference*.
    
    Example: 03211ecf-xxxx-4306-xxxx-6e939bfxxxxx
  --password
    required    string    body    Password for logging in to the CBH instance.
    
    The password can contain 8 to 32 characters, excluding **amdin**, **nidma**, and their uppercase letters. The password must contain at least three types of the following characters: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*). The password cannot contain more than two consecutive identical characters (case-sensitive).
  --region
    required    string    body    ID of the site where the CBH instance was created.
    
    
    For details, see "Querying CBH Instance Specifications."
  --specification
    required    string    body    ID of the specification of the CBH instance to be created, for example:
    - **cbh.basic.50**
    - **cbh.enhance.50**
    
    For details, see "Querying CBH Instance Specifications."
  --attach_disk_size
    optional    integer    body    Additional disk size. Unit: TB
    
    NOTE
    The total size of the additional disk and the built-in disk cannot exceed 300 TB.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
    
    The default value is **0**.
  --ipv6_enable
    optional    boolean    body    Whether the CBH instance supports IPv6 addresses.
    
    The default value is **false**.
  --is_auto_pay
    optional    integer    body    Whether an order is automatically paid from your Huawei Cloud account.
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.)
    
    The default value is **0**.
  --is_auto_renew
    optional    integer    body    Whether auto-renewal is enabled.
    - **1**: Auto-renewal is enabled.
    - **0**: Auto-renewal is disabled.
    
    The default value is **0**.
  --network.private_ip.floating_ip
    optional    string    body    Floating IP address.
  --network.private_ip.ip
    optional    string    body    Private IP address.
  --network.private_ip.slave_ip
    optional    string    body    Private IP address of standby instance.
  --network.public_ip.id
    optional    string    body    ID of the EIP.
  --network.public_ip.public_eip
    optional    string    body    Elastic IP address.
  --period_num
    optional    integer    body    Number of subscription periods. (Mandatory for the yearly/monthly billing mode)
    - If **period_type** is set to **2** (month), the value ranges from **1** to **9**.
    - If **period_type** is set to **3** (year), the value ranges from **1** to **10**.
  --period_type
    optional    integer    body    Subscription type. (Mandatory for the yearly/monthly billing mode)
    - **2**: month
    - **3**: year
  --slave_availability_zone
    optional    string    body    Name of the AZ where the standby CBH instance is located. (This parameter is not required when only a single-node instance is created.)
    
    For details, see "Obtaining AZs Where CBH Is Available."
  --tags.[N].key
    optional    string    body    Tag key. A tag key can contain up to 128 characters.
  --tags.[N].value
    optional    string    body    Tag value. Each value can contain a maximum of 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH CreateInstance/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH CreateInstance/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attach_disk_size": 0,
    "availability_zone": "string",
    "charging_mode": 0,
    "enterprise_project_id": "string",
    "instance_name": "string",
    "ipv6_enable": true,
    "is_auto_pay": 0,
    "is_auto_renew": 0,
    "network": {
      "private_ip": {
        "floating_ip": "string",
        "ip": "string",
        "slave_ip": "string"
      },
      "public_ip": {
        "id": "string",
        "public_eip": "string"
      },
      "security_groups": [
        {
          "id": "string"
        }
      ],
      "subnet_id": "string",
      "vpc_id": "string"
    },
    "password": "string",
    "period_num": 0,
    "period_type": 0,
    "region": "string",
    "slave_availability_zone": "string",
    "specification": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH CreateInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS22xxx82xx5AssGxxx"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

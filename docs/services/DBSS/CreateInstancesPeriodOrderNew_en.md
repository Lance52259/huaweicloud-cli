# CreateInstancesPeriodOrderNew

Creating an Audit Instance in Yearly/Monthly Billing Mode

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/audit/charge/period/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    Availability zone to which the ECS belongs. (Primary and secondary AZs are separated by commas. Example: az1.dc1,az2.dc2)
  --charging_mode
    required    integer    body    Billing mode:
    - **0**: yearly/monthly billing mode.
    - **1**: Pay-per-use
  --cloud_service_type
    required    string    body    Service type.
    - hws.service.type.dbss: database audit
  --flavor_ref
    required    string    body    Specifies the ID of the specifications used by the ECS.
  --is_auto_renew
    required    integer    body    Auto-renew. The options are as follows:
    - **1**: auto-renewal enabled
    - **0**: auto-renewal disabled
  --name
    required    string    body    Instance name Range:
    - The value can contain a maximum of 64 characters, including letters, digits, underscores (_), and hyphens (-).
  --nics.[N].subnet_id
    required    string    body    ID of the subnet on which the NIC works.
  --period_num
    required    integer    body    Number of subscription periods
  --period_type
    required    integer    body    Subscription period type. The value can be:
    - **0**: day
    - **1**: week
    - **2**: month
    - **3**: year
    - **4**: hour
    - **5**: absolute time
  --product_infos.[N].cloud_service_type
    required    string    body    Service type.
    - hws.service.type.dbss: database audit
  --product_infos.[N].product_id
    required    string    body    Product ID
  --product_infos.[N].resource_spec_code
    required    string    body    Resource specifications. The value can be:
    - dbss.bypassaudit.low: basic edition
    - dbss.bypassaudit.medium: advanced edition
    - dbss.bypassaudit.high: professional edition
  --product_infos.[N].resource_type
    required    string    body    Resource type.
    - hws.resource.type.dbss: database audit
  --region
    required    string    body    ID of the region where the ECS is located.
  --security_groups.[N].id
    required    string    body    Specifies the ID of the security group corresponding to the ECS. This ID takes effect for the NIC configured on the ECS.
  --subscription_num
    required    integer    body    Number of subscriptions.
    Only one set of DBSS can be subscribed to.
  --vpc_id
    required    string    body    VPC ID
  --comment
    optional    string    body    Remarks.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. Mandatory for interconnecting with EPS.
  --nics.[N].ip_address
    optional    string    body    IP address. If this parameter is left blank or is set to an empty string, the IP address is automatically allocated.
  --product_infos.[N].product_spec_desc
    optional    string    body    Product specification description. JSON character string format: {"specDesc":{"zh-cn":{"key1":"value1"},"en-us":{"key1":"value1"}}}
  --promotion_info
    optional    string    body    Discount information.
  --tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 characters.
  --tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS CreateInstancesPeriodOrderNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS CreateInstancesPeriodOrderNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "value",
    "charging_mode": 1,
    "cloud_service_type": "value",
    "comment": "value",
    "enterprise_project_id": "value",
    "flavor_ref": "value",
    "is_auto_renew": 1,
    "name": "value",
    "nics": [
      {
        "ip_address": "value",
        "subnet_id": "value"
      }
    ],
    "period_num": 1,
    "period_type": 1,
    "product_infos": [
      {
        "cloud_service_type": "value",
        "product_id": "value",
        "product_spec_desc": "value",
        "resource_spec_code": "value",
        "resource_type": "value"
      }
    ],
    "promotion_info": "value",
    "region": "value",
    "security_groups": [
      {
        "id": "value"
      }
    ],
    "subscription_num": 1,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS CreateInstancesPeriodOrderNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    Description
  code
    string    Return code
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "0",
  "description": "Success",
  "order_id": "CS1710190909OGQIS"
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

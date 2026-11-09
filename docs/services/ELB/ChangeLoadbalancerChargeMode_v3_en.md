# ChangeLoadbalancerChargeMode

This API is used to change the billing mode of a load balancer. You can change:
+ **Pay-per-Use** to **Yearly/Monthly**.
+ Pay-per-use billing by flavor to pay-per-use billing by usage. 
+ Pay-per-use billing by usage to pay-per-use billing by flavor.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/change-charge-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_mode
    required    string    body    **Definition**: Specifies the billing mode of the load balancer.
    
    **Constraints**: N/A
    
    **Range**: **prepaid** indicates yearly/monthly.
    
    **Default value**: N/A
  --loadbalancer_ids.[N]
    required    array<string>    body    **Definition**: Specifies the IDs of load balancers whose billing mode needs to be changed.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pay_type
    optional    string    body    **Definition**: Specifies the billing mode.
    
    **Constraints**: N/A
    
    **Range**:
    - **postpaid**: pay-per-use
    - **prepaid**: yearly/monthly
    
    **Default value**: N/A
    
    Note: If this parameter is not specified, **charge_mode** can only be **prepaid** so that you can change the billing mode from **postpaid** to **prepaid**.
  --prepaid_options.auto_pay
    optional    boolean    body    **Definition**: Specifies whether the payment will be automatically deducted from your account balance when an order is submitted.
    
    **Constraints**: If you use the automatic payment mode, only your account balance can be used. If you want to use a voucher, do not use the automatic payment mode, and select the voucher for the payment in the Billing Center.
    
    **Range**:
    - **true**: The order will be automatically paid.
    - **false**: The order will not be automatically paid.
    
    **Default value**: **false**
  --prepaid_options.auto_renew
    optional    boolean    body    **Definition**: Specifies whether to automatically renew the subscription.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: Subscriptions will be automatically renewed.
    - **false**: Subscriptions will not be automatically renewed.
    
    **Default value**: **false**
  --prepaid_options.cloud_service_console_url
    optional    string    body    **Definition**: Specifies the console URL of the cloud service to be displayed. After an order is paid, the URL is embedded on the page indicating a successful payment.
    This parameter is required only for the console and is invisible in the API reference.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --prepaid_options.include_publicip
    optional    boolean    body    **Definition**: Specifies whether to change the pay-per-use EIP using the dedicated bandwidth to a yearly/monthly EIP.
    After a pay-per-use EIP is changed to a yearly/monthly EIP, it can be unbound from the load balancer and bound to another instance, and can be released.
    
    **Constraints**: Only pay-per-use EIPs that use dedicated bandwidths can be changed to yearly/monthly.
    
    **Range**:
    - **true**: The billing mode of the EIP will also be changed to yearly/monthly.
    - **false**: Only the billing mode of the load balancer will be changed.
    
    **Default value**: **false**
  --prepaid_options.period_num
    optional    integer    body    **Definition**: Specifies the number of subscription periods. The value varies with the operation policy.
    
    **Constraints**: N/A
    
    **Range**:
    - The value ranges from 1 to 9, if **period_type** is set to **month**.
    - The value ranges from 1 to 3, if **period_type** is set to **year**.
    
    **Default value**: **1**
  --prepaid_options.period_type
    optional    string    body    **Definition**: Specifies the subscription period type.
    
    **Constraints**: N/A
    
    **Range**:
    - **month**: monthly subscription
    - **year**: yearly subscription
    
    **Default value**: **month**
  --prepaid_options.publicip_ids.[N]
    optional    array<string>    body    **Definition**: Specifies the IDs of the EIPs whose billing mode you want to change to yearly/monthly.
    
    **Constraints**:
    - This parameter cannot be specified if **include_publicip** is set to **false**.
    - If **include_publicip** is set to **true** and this parameter is not specified, the billing mode of all IPv4 EIPs will be changed to yearly/monthly.
    - If **include_publicip** is set to **true** and this parameter is specified, only the billing mode of specified IPv4 EIPs will be changed to yearly/monthly.
    - If **include_publicip** is set to **true** and this parameter is left blank, the billing mode of no IPv4 EIPs will be changed to yearly/monthly, working as if **include_publicip** were set to **false**.
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ChangeLoadbalancerChargeMode/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ChangeLoadbalancerChargeMode/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charge_mode": "prepaid",
    "loadbalancer_ids": [
      {}
    ],
    "pay_type": "postpaid",
    "prepaid_options": {
      "auto_pay": true,
      "auto_renew": true,
      "cloud_service_console_url": "string",
      "include_publicip": true,
      "period_num": 0,
      "period_type": "month",
      "publicip_ids": [
        {}
      ]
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
hcloud ELB ChangeLoadbalancerChargeMode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eip_id_list.[N]
    array<string>    **Definition**: Specifies the EIP IDs after the order for changing the billing mode of the load balancers to yearly/monthly is placed.
    
    **Range**: N/A
  loadbalancer_id_list.[N]
    array<string>    **Definition**: Specifies the load balancer IDs after the order for changing the billing mode of the load balancers to yearly/monthly is placed.
    
    **Range**: N/A
  order_id
    string    **Definition**: Specifies the order number for changing a per-per-use load balancer to a yearly/monthly load balancer.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancer_id_list": [
    "04a50d72-8b7c-44f7-9d9a-ea0a81b39abd"
  ],
  "order_id": "CS2209131439AUB2T",
  "request_id": "53443694b0ac85460063a622630a5e95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

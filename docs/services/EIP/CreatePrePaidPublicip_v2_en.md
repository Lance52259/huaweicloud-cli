# CreatePrePaidPublicip

Assign a yearly/monthly EIP.

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/publicips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth.share_type
    required    string    body    Bandwidth type
    The value can be PER (dedicated bandwidth) or WHOLE (shared bandwidth).
    If this parameter is set to WHOLE, the bandwidth ID must be specified.
  --publicip.type
    required    string    body    EIP type
     The value can be 5_telcom, 5_union, 5_bgp (dynamic BGP), 5_sbgp (static BGP), or 5_ipv6.
     CN Northeast-Dalian: 5_telcom and 5_union
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp, 5_sbgp, and 5_ipv6
     AP-Hong Kong: 5_bgp
     AP-Bangkok: 5_bgp
     AP-Singapore: 5_bgp
     AF-Johannesburg: 5_bgp
     CN Southwest-Guiyang1: 5_bgp and 5_sbgp
     CN North-Beijing4: 5_bgp and 5_sbgp
     The configured value must be supported by the system. publicip_id is an IPv4 port. If publicip_type is not specified, the default value is 5_bgp.
  --bandwidth.charge_mode
    optional    string    body    Whether the billing is based on traffic or bandwidth.
    The value can be bandwidth or traffic.
     If this parameter is left blank or is null character string, default value bandwidth is used.
     For IPv6 addresses, the default parameter value is bandwidth outside China and is traffic in China. If the value is traffic, the bandwidth is billed by traffic.
  --bandwidth.id
    optional    string    body    Bandwidth ID
     You can specify an existing shared bandwidth when assigning an EIP that uses the bandwidth whose type is WHOLE.
     Value: ID of the bandwidth of type WHOLE
  --bandwidth.name
    optional    string    body    Bandwidth name
     The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
     This parameter is mandatory when share_type is set to PER. This parameter will be ignored when share_type is set to WHOLE with an ID specified.
  --bandwidth.size
    optional    integer    body    Bandwidth size
     The value ranges from 1 Mbit/s to 2000 Mbit/s by default. (The specific range may vary by region. You can see the available bandwidth range on the management console.)
     This parameter is mandatory when share_type is set to PER. This parameter will be ignored when share_type is set to WHOLE with an ID specified.
     The minimum increment for bandwidth adjustment varies depending on the bandwidth range. The details are as follows:
     The minimum increment is 1 Mbit/s if the allowed bandwidth ranges from 0 Mbit/s to 300 Mbit/s (with 300 Mbit/s included).
     The minimum increment is 50 Mbit/s if the allowed bandwidth ranges from 300 Mbit/s to 1,000 Mbit/s.
     The minimum increment is 500 Mbit/s if the allowed bandwidth is greater than 1,000 Mbit/s.
  --enterprise_project_id
    optional    string    body    Enterprise project ID The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-).
     When you assign an EIP, associate an enterprise project ID with the EIP.
     If this parameter is not specified, the default value is 0.
  --extendParam.charge_mode
    optional    string    body    Billing mode
     The value can be:
     prePaid - Yearly/monthly
     postPaid- Pay-per-use
     If this parameter is set to postPaid, other extendParam fields will be ignored.
  --extendParam.is_auto_pay
    optional    boolean    body    Whether an order is automatically paid from the customer's account without manual operations.
     The value can be:
     true: An order is automatically paid from from the account balance.
     false: An order is only submitted and must be manually paid by the user.
     If you use the automatic payment mode, only your account balance can be used. If you want to use a voucher, do not use the automatic payment mode, and select the voucher for the payment in the Billing Center.
  --extendParam.is_auto_renew
    optional    boolean    body    Whether to enable automatic renewal
     The value can be:
     false: Auto renewal is not enabled.
     true: Auto renewal is enabled.
     After the subscription expires, the system automatically renews the subscription for one month by default (the automatic renewal period may change). For details, contact customer service.
  --extendParam.period_num
    optional    integer    body    Subscription duration.
     Value range: (subject to change according to the operations policy)
     If period_type is set to month, the parameter value ranges from 1 to 9.
     If period_type is set to year, the parameter value ranges from 1 to 3.
     Constraints: The constraints for period_num are the same as those for period_type.
  --extendParam.period_type
    optional    string    body    Subscription unit
     The value can be:
     month- The unit is month.
     year- The unit is year.
     Constraints: If you specify the shared bandwidth ID when you assign an EIP that is billed on a yearly/monthly basis, this parameter is optional. This parameter is mandatory when you assign a yearly/monthly EIP that does not use a shared bandwidth.
     If you choose to use a shared bandwidth when you assign an EIP, the expiration time of the bandwidth is the same as that of the EIP.
  --publicip.alias
    optional    string    body    EIP name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --publicip.ip_version
    optional    integer    body    EIP version
     The value can be 4 and 6. 4 indicates an IPv4 address, and 6 indicates an IPv6 address.
     The configured value must be supported by the system.
     If this parameter is left blank or is an empty string, an IPv4 address is assigned by default.
  --publicip.port_id
    optional    string    body    Port ID
     Constraints: The value must be an existing port ID. If the specified port ID does not exist or has already been bound with an EIP, an error message will be displayed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP CreatePrePaidPublicip/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP CreatePrePaidPublicip/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth": {
      "charge_mode": "bandwidth",
      "id": "string",
      "name": "string",
      "share_type": "WHOLE",
      "size": 0
    },
    "enterprise_project_id": "string",
    "extendParam": {
      "charge_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "month"
    },
    "publicip": {
      "alias": "string",
      "ip_version": 4,
      "port_id": "string",
      "type": "string"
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
hcloud EIP CreatePrePaidPublicip/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publicip.bandwidth_size
    integer    Bandwidth size in Mbit/s
  publicip.create_time
    string    Time (UTC) when the EIP was assigned.
  publicip.id
    string    ID of the EIP, which uniquely identifies the EIP
  publicip.public_ip_address
    string    The obtained EIP if only IPv4 EIPs are available, or the IPv4 EIP corresponding to the IPv6 EIP if IPv6 EIPs are available
  publicip.status
    string    EIP status
     The value can be FREEZED, BIND_ERROR, BINDING, PENDING_DELETE, PENDING_CREATE, NOTIFYING, NOTIFY_DELETE, PENDING_UPDATE, DOWN (the EIP is in the unbound status), ACTIVE (the EIP is in the bound status), ELB (the EIP is bound to a load balancer), VPN (the EIP is bound to a VPN), or ERROR (an exception occurs).
  publicip.tenant_id
    string    Project ID
  publicip.type
    string    EIP type
     The value can be 5_telcom, 5_union, 5_bgp (dynamic BGP), 5_sbgp (static BGP), or 5_ipv6.
     CN Northeast-Dalian: 5_telcom and 5_union
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp, 5_sbgp, and 5_ipv6
     AP-Hong Kong: 5_bgp
     AP-Bangkok: 5_bgp
     AP-Singapore: 5_bgp
     AF-Johannesburg: 5_bgp
     CN Southwest-Guiyang1: 5_bgp and 5_sbgp
     CN North-Beijing4: 5_bgp and 5_sbgp
     The configured value must be supported by the system. publicip_id is an IPv4 port. If publicip_type is not specified, the default value is 5_bgp.
  publicip.public_ipv6_address
    string    Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  publicip.ip_version
    integer    IP address version. The value can be 4 or 6.
  publicip.enterprise_project_id
    string    Enterprise project ID The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-).
     When you assign an EIP, associate an enterprise project ID with the EIP.
  publicip.alias
    string    EIP name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  order_id
    string    Order ID (returned in the yearly/monthly scenario)
  publicip_id
    string    EIP ID (returned in the yearly/monthly scenario)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS1802081410IMDRN",
  "publicip_id": "f588ccfa-8750-4d7c-bf5d-2ede24414706"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

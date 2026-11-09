# CreateNatGateway

This API is used to create a public NAT gateway.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v2/{{project_id}}/nat_gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nat_gateway.internal_network_id
    required    string    body    Specifies the network ID of the downstream interface (the next hop of DVR) of the public NAT gateway.
  --nat_gateway.name
    required    string    body    Specifies the name of a public NAT gateway. The name can contain a maximum of 64 characters.
    Only digits, letters, underscores (_), and hyphens (-) are allowed.
  --nat_gateway.router_id
    required    string    body    Specifies the VPC ID.
  --nat_gateway.spec
    required    string    body    Specifies the public NAT gateway specifications.
    The options are as follows:
    - 1: small, which supports a maximum of 10,000 SNAT connections
    - 2: medium, which supports a maximum of 50,000 SNAT connections
    - 3: large, which supports a maximum of 200,000 SNAT connections
    - 4: extra-large, which supports a maximum of 1,000,000 SNAT connections
    - 5: enterprise-class, which supports up to 10,000,000 SNAT connections.
  --nat_gateway.description
    optional    string    body    Provides supplementary information about the public NAT gateway. The description can contain a maximum of 255 characters.
  --nat_gateway.enterprise_project_id
    optional    string    body    Specifies
    the ID of the enterprise project associated with the public NAT gateway when the NAT gateway is created.
    For more information about the enterprise project and how to obtain the enterprise project ID, see the Enterprise Management User Guide.
  --nat_gateway.ngport_ip_address
    optional    string    body    Specifies the private IP address of the public NAT gateway, which is allocated by the subnet in the VPC.
  --nat_gateway.prepaid_options.is_auto_pay
    optional    boolean    body    Whether the payment will be automatically deducted from your account balance when an order is submitted.
  --nat_gateway.prepaid_options.is_auto_renew
    optional    boolean    body    Whether to enable auto renewal.
    true: Auto renewal is enabled.
    false: Auto renewal is disabled.
  --nat_gateway.prepaid_options.period_num
    optional    integer    body    Number of subscription periods. The value varies depending on the operations policy.
    The value ranges from 1 to 9, if period_type is set to month.
    The value ranges from 1 to 3, if period_type is set to year.
  --nat_gateway.prepaid_options.period_type
    optional    string    body    Subscription period type. There are two options:
    - month: indicates that the service is subscribed by month.
    - year: indicates that the service is subscribed by year.
  --nat_gateway.session_conf.icmp_session_expire_time
    optional    integer    body    Specifies the ICMP session duration length.
  --nat_gateway.session_conf.tcp_session_expire_time
    optional    integer    body    Specifies the TCP session duration length.
  --nat_gateway.session_conf.tcp_time_wait_time
    optional    integer    body    Specifies how long the side that actively closed the TCP connection is in the TIME_WAIT state.
  --nat_gateway.session_conf.udp_session_expire_time
    optional    integer    body    Specifies the UDP session duration length.
  --nat_gateway.tags.[N]
    optional    array<string>    body    supported types such as: a*b
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT CreateNatGateway --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT CreateNatGateway --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nat_gateway": {
      "description": "nat-gateway-description",
      "enterprise_project_id": "0",
      "internal_network_id": "string",
      "name": "nat01",
      "ngport_ip_address": "string",
      "prepaid_options": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 0,
        "period_type": "month"
      },
      "router_id": "string",
      "session_conf": {
        "icmp_session_expire_time": 0,
        "tcp_session_expire_time": 0,
        "tcp_time_wait_time": 0,
        "udp_session_expire_time": 0
      },
      "spec": "1",
      "tags": [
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
hcloud NAT CreateNatGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  nat_gateway.id
    string    Specifies the ID of the public NAT gateway.
  nat_gateway.tenant_id
    string    Specifies the project ID.
  nat_gateway.name
    string    Specifies the name of a public NAT gateway. The name can contain a maximum of 64 characters.
  nat_gateway.description
    string    Provides supplementary information about the public NAT gateway. The description can contain a maximum of 255 characters.
  nat_gateway.spec
    string    Specifies the public NAT gateway specifications.
    The options are as follows:
    - 1: small, which supports a maximum of 10,000 SNAT connections
    - 2: medium, which supports a maximum of 50,000 SNAT connections
    - 3: large, which supports a maximum of 200,000 SNAT connections
    - 4: extra-large, which supports a maximum of 1,000,000 SNAT connections
    - 5: enterprise-class, which supports up to 10,000,000 SNAT connections.
  nat_gateway.status
    string    Specifies the status of the public NAT gateway. 
    The value can be: 
    - ACTIVE: The public NAT gateway is available. 
    - PENDING_CREATE: The public NAT gateway is being created. 
    - PENDING_UPDATE: The public NAT gateway is being updated. 
    - PENDING_DELETE: The public NAT gateway is being deleted. 
    - INACTIVE: The public NAT gateway is unavailable.
  nat_gateway.admin_state_up
    boolean    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  nat_gateway.created_at
    string    Specifies the time when the public NAT gateway is created, format yyyy-mm-ddThh:mm:ssZ.
  nat_gateway.router_id
    string    Specifies the VPC ID.
  nat_gateway.internal_network_id
    string    Specifies the network ID of the downstream interface (the next hop of DVR) of the public NAT gateway.
  nat_gateway.enterprise_project_id
    string    Specifies
    the ID of the enterprise project associated with the public NAT gateway when the NAT gateway is created.
  nat_gateway.session_conf.tcp_session_expire_time
    integer    Specifies the TCP session duration length.
  nat_gateway.session_conf.udp_session_expire_time
    integer    Specifies the UDP session duration length.
  nat_gateway.session_conf.icmp_session_expire_time
    integer    Specifies the ICMP session duration length.
  nat_gateway.session_conf.tcp_time_wait_time
    integer    Specifies how long the side that actively closed the TCP connection is in the TIME_WAIT state.
  nat_gateway.ngport_ip_address
    string    Specifies the private IP address of the public NAT gateway, which is allocated by the subnet in the VPC.
  nat_gateway.billing_info
    string    Order information. This parameter is available only when a period resource is subscribed. This parameter is left blank when a on demand resource is subscribed.
  nat_gateway.dnat_rules_limit
    integer    Maximum number of DNAT rules under the public NAT gateway. The default value is 200.
  nat_gateway.snat_rule_public_ip_limit
    integer    Maximum number of EIPs in the EIP pool of the SNAT rule under the public NAT gateway. The default value is 20.
  nat_gateway.pps_max
    integer    Specifies the maximum number of data packets that can be received or sent by a NAT gateway per second, indicating its traffic handling capacity.
  nat_gateway.bps_max
    integer    Specifies the maximum amount of data that can be transmitted over the public NAT gateway per second. Unit: Mbit/s
  order_id
    string    Specifies the order ID.
  nat_gateway_id
    string    Specifies the public NAT gateway ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "nat_gateway": {
    "admin_state_up": true,
    "billing_info": null,
    "created_at": "2019-04-22 08:47:13.572361",
    "description": "my nat gateway 01",
    "dnat_rules_limit": 200,
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "14338426-6afe-4019-996b-3a9525296e11",
    "internal_network_id": "89d66639-aacb-4929-969d-07080b0f9fd9",
    "name": "nat_001",
    "ngport_ip_address": "192.168.0.138",
    "router_id": "d84f345c-80a1-4fa2-a39c-d0d397c3f09a",
    "session_conf": {
      "icmp_session_expire_time": 10,
      "tcp_session_expire_time": 900,
      "tcp_time_wait_time": 5,
      "udp_session_expire_time": 300
    },
    "snat_rule_public_ip_limit": 20,
    "spec": "1",
    "status": "PENDING_CREATE",
    "tenant_id": "70505c941b9b4dfd82fd351932328a2f"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

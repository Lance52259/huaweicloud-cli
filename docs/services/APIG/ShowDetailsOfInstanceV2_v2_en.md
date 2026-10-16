# ShowDetailsOfInstanceV2

This API is used to query the details of a dedicated gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
```

## Examples

```bash
hcloud APIG ShowDetailsOfInstanceV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zone_ids": "[xx-xxx-7a, xx-xxx-7b]",
  "bandwidth_charging_mode": "bandwidth",
  "bandwidth_size": 5,
  "cbc_operation_locks": [
    {
      "lock_scene": "TO_PERIOD_LOCK",
      "lock_source_id": "CxxxxxxxxxxxM"
    }
  ],
  "charging_mode": 0,
  "create_time": 1635890506328,
  "description": "test create instance",
  "eip_address": null,
  "eip_ipv6_address": null,
  "enable_fullstack_ipv6": true,
  "endpoint_service": null,
  "endpoint_services": [
    {
      "created_at": "2021-8-03 06:04:43",
      "service_name": "xx-xxx-7a.apig.20bc4a91-1542-43s2-a278-b1e49c0hh6f9"
    }
  ],
  "enterprise_project_id": "0",
  "id": "8dfxxxxxxxxxxxxxxxxxxxxxxxxxx00p",
  "ingress_bandwidth_charging_mode": "bandwidth",
  "ingress_ip": "192.168.0.152",
  "ingress_ip_v6": null,
  "instance_name": "apig-demo",
  "instance_status": 6,
  "instance_version": "acc6d368a3cb4d47840380bf62b0ab32",
  "loadbalancer_provider": "elb",
  "maintain_begin": "22:00:00",
  "maintain_end": "02:00:00",
  "nat_eip_address": "xxx.xxx.xxx.xxx",
  "nat_eip_ipv6_cidr": null,
  "node_ips": {
    "livedata": [],
    "shubao": [
      "192.168.0.123",
      "192.168.0.114"
    ]
  },
  "node_ipv6_ips": {
    "livedata": [],
    "shubao": [
      "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b81",
      "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b84"
    ]
  },
  "privateips": [
    {
      "bandwidth_size": 5,
      "ip_address": "xxx.xxx.xxx.xxx",
      "ipv6_address": "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b8"
    }
  ],
  "project_id": "78xxxxxxxxxxxxxxxxxxxxxxxxxxxxoi",
  "public_ipv6_ips": [
    "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b83",
    "xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:6fee"
  ],
  "publicips": [
    {
      "bandwidth_size": 5,
      "ip_address": "xxx.xxx.xxx.xxx",
      "ipv6_address": "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b8"
    }
  ],
  "roma_eip_address": null,
  "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
  "spec": "BASIC",
  "status": "Running",
  "subnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
  "supported_features": [
    "lts",
    "gateway_responses",
    "ratelimit",
    "request_body_size",
    "backend_timeout",
    "app_token",
    "app_basic",
    "app_secret",
    "multi_auth",
    "route",
    "sign_basic",
    "app_route",
    "backend_client_certificate",
    "ssl_ciphers",
    "cors",
    "app_quota",
    "app_acl",
    "real_ip_from_xff",
    "set_resp_headers",
    "vpc_backup",
    "throttle_strategy",
    "watch_instance",
    "sign_aes",
    "mock_status_code_and_header",
    "backend_retry_count",
    "custom_log",
    "real_ip_header_getter",
    "policy_sys_param",
    "vpc_name_modifiable",
    "breaker",
    "default_group_host_trustlist"
  ],
  "type": null,
  "unreliable_ips": [
    "192.xx.xxx.xxx"
  ],
  "user_id": "e966ff7227ef4df49df7d57aaf00f8ed",
  "virsubnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
  "vpc_id": "0402ea19-5457-4032-9d1b-eb48b98f6c66"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIC.7302",
  "error_msg": "Instance not found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

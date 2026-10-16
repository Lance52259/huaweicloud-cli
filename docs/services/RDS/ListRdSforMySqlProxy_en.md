# ListRdSforMySqlProxy

Querying Proxy Instances.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud RDS ListRdSforMySqlProxy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "max_proxy_node_num": 4,
  "max_proxy_num": 4,
  "proxy_query_info_list": [
    {
      "master_instance": {
        "available_zones": [
          {
            "code": "cn-southwest-244c",
            "description": "az3"
          }
        ],
        "id": "920ec36cef814a8b830a5bed50d9a088in01",
        "name": "rds-2c54",
        "status": "normal",
        "weight": 0
      },
      "proxy": {
        "address": "10.0.2.205",
        "alt_flag": false,
        "connection_pool_type": "CLOSED",
        "cpu": "2",
        "delay_threshold_in_seconds": 30,
        "dns_name": "",
        "flavor_info": {
          "code": "rds.proxy.large.2",
          "group_type": "X86"
        },
        "force_read_only": false,
        "mem": "4",
        "mode": "Cluster",
        "name": "test-hll",
        "node_num": 2,
        "nodes": [
          {
            "az_code": "cn-southwest-244c",
            "frozen_flag": 0,
            "id": "3079919890f24fb8ab284571fc409058pn01",
            "role": "master",
            "status": "NORMAL"
          },
          {
            "az_code": "cn-southwest-244c",
            "frozen_flag": 0,
            "id": "804430ac9068419fa5e49d5ca0684172pn01",
            "role": "master",
            "status": "NORMAL"
          }
        ],
        "pay_mode": "0",
        "pool_id": "e06ecf4dfea8409690c87a9ee6582b0dpo01",
        "port": 3306,
        "proxy_mode": "readwrite",
        "route_mode": 1,
        "seconds_level_monitor_fun_status": "off",
        "ssl_option": false,
        "status": "NORMAL",
        "subnet_id": "2f75f35c-62ca-43b7-9954-8fd1e6be4641",
        "support_balance_route_mode": true,
        "support_proxy_ssl": true,
        "support_switch_connection_pool_type": true,
        "support_transaction_split": true,
        "transaction_split": "false"
      },
      "proxy_security_group_check_result": false,
      "readonly_instances": [
        {
          "available_zones": [
            {
              "code": "cn-southwest-244c",
              "description": "az3"
            }
          ],
          "id": "f9462b58982d484fb64fd9880504d863in01",
          "name": "replica-f966",
          "status": "abnormal",
          "weight": 0
        }
      ]
    }
  ],
  "support_balance_route_mode_for_favored_version": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The instance name already exists."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

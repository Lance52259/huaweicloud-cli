# ListRdSforMySqlProxy

查询数据库代理信息列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud RDS ListRdSforMySqlProxy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

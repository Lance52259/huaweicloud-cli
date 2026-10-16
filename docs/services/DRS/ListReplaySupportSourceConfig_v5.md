# ListReplaySupportSourceConfig

根据参数不同，可查询当前环境的流量回放支持的源数据库相关配置，包括源数据库来源、流量文件来源和流量文件类型。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/support-replay-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

```bash
hcloud DRS ListReplaySupportSourceConfig/v5 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_list.[N].engine_type
    string    流量回放源数据库引擎类型
  config_list.[N].source_endpoint_type
    string    流量回放源数据库类型
  config_list.[N].source_db_origin
    string    流量回放源数据库来源
  config_list.[N].traffic_source
    string    流量回放流量文件来源
  config_list.[N].support_traffic_types.[N]
    array<string>    流量回放流量类型
  config_list.[N].support_os_types.[N]
    array<string>    流量回放agent支持的操作系统
  config_list.[N].support_mirror_database_types.[N]
    array<string>    流量回放引擎支持的镜像库
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_list": [
    {
      "engine_type": "mysql",
      "source_db_origin": "ali_rds_mysql",
      "source_endpoint_type": "offline",
      "support_mirror_database_types": [
        "mysql"
      ],
      "support_os_types": null,
      "support_traffic_types": [
        "audit_log",
        "all_sql",
        "pcap",
        "mysql"
      ],
      "traffic_source": "sdk"
    },
    {
      "engine_type": "mysql",
      "source_db_origin": "ali_rds_mysql",
      "source_endpoint_type": "offline",
      "support_mirror_database_types": [
        "mysql"
      ],
      "support_os_types": null,
      "support_traffic_types": [
        "pcap",
        "all_sql",
        "audit_log",
        "mysql"
      ],
      "traffic_source": "inner-sdk"
    },
    {
      "engine_type": "mysql",
      "source_db_origin": "ali_rds_mysql",
      "source_endpoint_type": "offline",
      "support_mirror_database_types": [
        "mysql"
      ],
      "support_os_types": [
        "linux",
        "aix",
        "windows"
      ],
      "support_traffic_types": [
        "all_sql",
        "pcap",
        "audit_log",
        "mysql"
      ],
      "traffic_source": "agent"
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

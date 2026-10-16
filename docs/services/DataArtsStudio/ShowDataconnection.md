# ShowDataconnection

查询单个数据连接信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-connections/{{data_connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间id
  --data_connection_id
    required    string    path    数据连接ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowDataconnection --cli-profile=profileName --project_id=value --workspace=value --data_connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dw_name
    string    数据连接名称
  dw_type
    string    数据连接类型
  dw_config
    object    连接动态变化配置项，每种连接略有区别，建议在界面进行调试
  agent_id
    string    代理id
  agent_name
    string    代理名称
  env_type
    integer    0：开发模式 1：生产模式。默认为0
  qualified_name
    string    数据连接限定名称
  dw_id
    string    数据连接id
  create_user
    string    数据连接创建者
  create_time
    number    数据连接创建时间，时间戳
  dw_catagory
    string    数据连接类别
  description
    string    连接描述信息
  update_type
    integer    0：创建 1：更新。默认为0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_id": "91f81a12-75c5-43ce-aab8-7149ecef3b17",
  "agetn_name": "cdm-4autotest-nodelete",
  "create_time": 1660275354557,
  "create_user": "ei_dayu_y00321344_01",
  "dw_category": "",
  "dw_config": {
    "agent_name": "cdm-4autotest-nodelete",
    "cas_port": "20009",
    "cluster_id": "353ff458-a560-413e-9b84-33f930cb8057",
    "cluster_name": "mrs_3x_autotest_do_not_del",
    "db_connection_url": "jdbc:hive2://192.168.0.152:28443",
    "db_driver_name": "org.apache.hive.jdbc.HiveDriver",
    "db_password": "xxxx",
    "db_user_name": "yrc",
    "default_zookeeper_port": "2181",
    "encrypt_value": "k3zCzEhrWZE0l/YaSdetRA==",
    "i_v": "7j/kFQAmJ6SWfMcU/Dej1g==",
    "ip": "192.168.0.152",
    "kms_id": "fc935e0f-b111-4974-aca3-f3064ba5be18",
    "kms_name": "KMS-9488",
    "master_ip": "192.168.0.150",
    "mrs_connection_type": "agent",
    "mrs_version": "MRS 3.1.2-LTS",
    "port": "28443",
    "safe_mode": "true"
  },
  "dw_id": "3f3f347859f74fe4a720c2485e03fe0c",
  "dw_name": "yuqiping_Hive",
  "dw_type": "HIVE",
  "env_type": 0,
  "qualified_name": "hive@192.168.0.152-mrs_3x_autotest_do_not_del.0833a5737480d53b2f25c010dc1a7b88-workspace-77b916afda2d4b40a418fe7a72b8a16f",
  "update_type": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

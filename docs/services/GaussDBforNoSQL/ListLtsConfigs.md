# ListLtsConfigs

分页查询实例关联的LTS日志配置信息。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/logs/lts-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --enterprise_project_id
    optional    string    query    根据企业项目ID精确搜索。
  --instance_id
    optional    string    query    根据实例ID精确搜索。
  --instance_name
    optional    string    query    根据实例名称模糊搜索。
  --limit
    optional    integer    query    查询记录数。取值范围：1~100，必须为数字。不传该参数时，默认查询前100条实例信息。
  --offset
    optional    integer    query    索引位置偏移量，表示从第一条数据偏移offset条数据后开始查询。取值必须为数字，不能为负数。默认取0值，表示从第一条数据开始查询。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListLtsConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListLtsConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ListLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    实例总记录数。
  instance_lts_configs.[N].instance.id
    string    实例ID。
  instance_lts_configs.[N].instance.name
    string    实例名称。
  instance_lts_configs.[N].instance.status
    string    实例状态。
    取值：
    - normal，表示实例正常。
    - abnormal，表示实例异常。
    - creating，表示实例创建中。
    - frozen，表示实例被冻结。
    - data_disk_full，表示实例磁盘已满。
    - createfail，表示实例创建失败。
    - enlargefail，表示实例扩容节点失败。
  instance_lts_configs.[N].instance.mode
    string    实例类型。
      -  取值为“Cluster”，表示GeminiDB Redis经典部署模式集群实例类型。
      -  取值为“CloudNativeCluster”，表示GeminiDB Redis云原生部署模式集群实例类型。
  instance_lts_configs.[N].instance.datastore.type
    string    数据库引擎。
  instance_lts_configs.[N].instance.datastore.version
    string    数据库版本号。
  instance_lts_configs.[N].instance.actions.[N]
    array<string>    实例正在执行的动作。
  instance_lts_configs.[N].instance.enterprise_project_id
    string    企业项目ID。
  instance_lts_configs.[N].instance.supported_log_types.[N]
    array<string>    日志类型。slow_log表示慢日志，audit_log表示审计日志。
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    日志类型。slow_log表示慢日志。
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    关联的LTS日志组ID，若enabled为false，表示最近一次关联的LTS日志组ID。
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    关联的LTS日志流ID，若enabled为false，表示最近一次关联的LTS日志流ID。
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    关联的LTS日志流是否启用，true代表已启用，false代表未启用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [
          "GROWING"
        ],
        "datastore": {
          "type": "redis",
          "version": "5.0"
        },
        "enterprise_project_id": "0",
        "id": "362b42f769ff45d884e1866f8ee00bb4in12",
        "mode": "RedisCluster",
        "name": "nosql-c316",
        "status": "normal",
        "supported_log_types": [
          "slow_log",
          "audit_log"
        ]
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "slow_log",
          "lts_group_id": "65442dd4-b8de-4e9f-8a80-b60aa0698354",
          "lts_stream_id": "5992dd29-fd11-4228-a852-5f6e578789c5"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

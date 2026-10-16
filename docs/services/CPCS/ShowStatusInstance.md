# ShowStatusInstance

CPCS服务创建的密码服务实例的状态监控

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/instance/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    query    应用ID，默认空字符串，默认查询所有应用。
  --cluster_id
    optional    string    query    集群ID，默认空字符串，默认查询所有集群。
  --filter
    optional    string    query    统计类型，默认min，默认用统计周期中数据的最小值。
  --from
    optional    integer    query    查询范围起始时间，毫秒时间戳，默认为0，默认查询三天前。
  --instance_id
    optional    string    query    集群ID，默认空字符串，默认查询所有集群。
  --period
    optional    integer    query    数据统计周期，默认0，默认为5分钟。
  --server_type
    optional    string    query    服务类型，默认空字符串，默认查询所有服务类型。
  --to
    optional    integer    query    查询范围终止时间，毫秒时间戳，默认为0，默认查询到当前时间。
```

## 请求示例

1. 执行 `hcloud CPCS ShowStatusInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowStatusInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "instance_id": "value",
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CPCS ShowStatusInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cpu_utils.[N].instance_list.[N].instance_name
    string    实例名称
  cpu_utils.[N].instance_list.[N].value
    integer    采集值
  cpu_utils.[N].timestamp
    integer    采集时间，UNIX时间戳，单位毫秒
  mem_utils.[N].instance_list.[N].instance_name
    string    实例名称
  mem_utils.[N].instance_list.[N].value
    integer    采集值
  mem_utils.[N].timestamp
    integer    采集时间，UNIX时间戳，单位毫秒
  disk_utils.[N].instance_list.[N].instance_name
    string    实例名称
  disk_utils.[N].instance_list.[N].value
    integer    采集值
  disk_utils.[N].timestamp
    integer    采集时间，UNIX时间戳，单位毫秒
  cpu_util_instance_names.[N]
    array<string>    CPU使用率对应实例名称
  mem_util_instance_names.[N]
    array<string>    内存使用率对应实例名称
  disk_util_instance_names.[N]
    array<string>    磁盘使用率对应实例名称
  cpu_util_averages.[N]
    array<number>    CPU使用率平均值
  mem_util_averages.[N]
    array<number>    内存使用率平均值
  disk_util_averages.[N]
    array<number>    磁盘使用率平均值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cpu_util_averages": [
    4.03,
    0
  ],
  "cpu_util_instance_names": [
    "dsfdsaaaaaa-0",
    "test_crypto-0"
  ],
  "cpu_utils": [
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 3.51
        }
      ],
      "timestamp": 1757416860002
    },
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 3.26
        }
      ],
      "timestamp": 1757416920002
    }
  ],
  "disk_util_averages": [
    7.627288135593223,
    0
  ],
  "disk_util_instance_names": [
    "dsfdsaaaaaa-0",
    "test_crypto-0"
  ],
  "disk_utils": [
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 7.62
        }
      ],
      "timestamp": 1757416860002
    },
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 7.62
        }
      ],
      "timestamp": 1757416920002
    }
  ],
  "mem_util_averages": [
    31.987796610169507,
    0
  ],
  "mem_util_instance_names": [
    "dsfdsaaaaaa-0",
    "test_crypto-0"
  ],
  "mem_utils": [
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 30.2
        }
      ],
      "timestamp": 1757416860002
    },
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 30.3
        }
      ],
      "timestamp": 1757416920002
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

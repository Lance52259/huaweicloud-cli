# CreateCollectConfig

保存云服务采集配置

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/collector/cloudlogs/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region_id
    optional    string    query    区域ID
  --config.[N].csvc_display
    required    string    body    云服务描述
  --config.[N].enable
    required    integer    body    启用状态：0未启用；1启用
  --config.[N].shards
    required    integer    body    所需分区数
  --config.[N].source_display
    required    string    body    数据源描述
  --config.[N].source_id
    required    integer    body    数据源ID
  --config.[N].ttl
    required    integer    body    数据生命周期
  --dataspace_id
    required    string    body    数据空间ID
  --dataspace_name
    required    string    body    数据空间名称
  --workspace_id
    required    string    body    工作空间 id
  --config.[N].accounts.[N]
    optional    array<string>    body    纳管账号列表(非跨账号场景不传递)
  --config.[N].action
    optional    string    body    操作
  --config.[N].alert
    optional    boolean    body    自动转告警的开关
  --config.[N].all_accounts
    optional    boolean    body    是否接入已纳管的全量账号
  --config.[N].csvc
    optional    string    body    云产品
  --config.[N].new_account_auto_access
    optional    boolean    body    新账号自动同步的开关
  --config.[N].source_name
    optional    string    body    日志名称
  --domain_id
    optional    string    body    账号ID
  --lts_config.[N].config_name
    optional    string    body    配置名称
  --lts_config.[N].description
    optional    string    body    描述
  --lts_config.[N].enable
    optional    string    body    是否开启
  --lts_config.[N].log_group_id
    optional    string    body    日志ID
  --lts_config.[N].log_stream_id
    optional    string    body    日志流ID
  --lts_config.[N].log_type
    optional    string    body    日志类型
  --lts_config.[N].log_type_prefix
    optional    string    body    日志前缀
  --lts_config.[N].pipe_alias
    optional    string    body    日志别名
```

## 请求示例

1. 执行 `hcloud SecMaster CreateCollectConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateCollectConfig/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": [
      {
        "accounts": [
          {}
        ],
        "action": "value",
        "alert": true,
        "all_accounts": true,
        "csvc": "value",
        "csvc_display": "value",
        "enable": 1,
        "new_account_auto_access": true,
        "shards": 1,
        "source_display": "value",
        "source_id": 1,
        "source_name": "value",
        "ttl": 1
      }
    ],
    "dataspace_id": "value",
    "dataspace_name": "value",
    "domain_id": "value",
    "lts_config": [
      {
        "config_name": "value",
        "description": "value",
        "enable": "value",
        "log_group_id": "value",
        "log_stream_id": "value",
        "log_type": "value",
        "log_type_prefix": "value",
        "pipe_alias": "value"
      }
    ],
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "region_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateCollectConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alert
    boolean    自动转告警的开关
  allow_alert
    boolean    能否开自动转告警
  allow_lts
    boolean    是否支持lts
  csvc_display
    string    云服务描述
  region
    string    局点
  source_display
    string    数据源描述
  success
    boolean    是否创建成功
  total
    integer    条数
  datasets.[N].csvc
    string    所属云服务,例如主机安全就填写hss
  datasets.[N].enable
    string    启用状态：0未启用；1启用
  datasets.[N].is_region
    integer    位置信息：1 region；0 global
  datasets.[N].reference.csvc_display
    string    云服务描述
  datasets.[N].reference.source_display
    string    数据源描述
  datasets.[N].reference.link
    string    链接
  datasets.[N].reference.csvc_help
    string    云服务帮助说明
  datasets.[N].reference.source_help
    string    数据源帮助说明
  datasets.[N].source_id
    integer    数据源ID
  datasets.[N].source_name
    string    数据源名称
  datasets.[N].target
    object    目标管道信息
  datasets.[N].type
    integer    订阅类型：1租户订阅；2租户行管订阅；3平台行管(当前都为1)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alert": true,
  "allow_alert": true,
  "allow_lts": false,
  "csvc_display": "主机安全",
  "datasets": [
    {
      "csvc": "hss",
      "enable": 1,
      "is_region": 0,
      "reference": {
        "csvc_display": "主机安全",
        "csvc_help": "xxxxx",
        "link": "cloud.com/xxx",
        "source_display": "主机安全告警",
        "source_help": "xxxxx"
      },
      "source_id": 27,
      "source_name": "hss_alarm",
      "target": {},
      "type": 1
    }
  ],
  "region": false,
  "source_display": "主机安全告警",
  "success": true,
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateCollectConfig

保存云服务采集配置

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/collector/cloudlogs/config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateCollectConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateCollectConfig/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config": [
      {
        "accounts": [
          {}
        ],
        "action": "CREATE（创建） DELETE（删除） ALL（全量数据）",
        "alert": true,
        "all_accounts": true,
        "csvc": "hss",
        "csvc_display": "主机安全",
        "enable": 1,
        "new_account_auto_access": true,
        "shards": 2,
        "source_display": "主机安全告警",
        "source_id": 27,
        "source_name": "主机安全告警",
        "ttl": 180
      }
    ],
    "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
    "dataspace_name": "cloudlogs_2b31ed520xxxxxxebedb6e57xxxxxxxx",
    "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx,0531ed520xxxxxxebedb6e57xxxxxxxx",
    "lts_config": [
      {
        "config_name": "配置",
        "description": "描述",
        "enable": "ACTIVE",
        "log_group_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
        "log_stream_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
        "log_type": "apig",
        "log_type_prefix": "lts_secsm_",
        "pipe_alias": "管道别名"
      }
    ],
    "workspace_id": "c22106ba-bede-453c-8488-b60c70bd6aed"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "region_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateCollectConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

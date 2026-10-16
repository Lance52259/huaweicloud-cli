# ListCollectConfig

获取云服务采集配置

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/collector/cloudlogs/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --csvc
    optional    string    query    云服务
  --domain_id
    optional    string    query    账号ID
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --query_statistics
    optional    boolean    query    是否查询云服务接入指标， 默认为 True
  --region_id
    optional    string    query    区域ID
  --sort_dir
    optional    string    query    排序顺序
  --sort_key
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud SecMaster ListCollectConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectConfig/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "csvc": "value",
    "domain_id": "value",
    "limit": 1,
    "offset": 1,
    "query_statistics": true,
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListCollectConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  all_vendors.[N].cloud_vendor
    string    云厂商ID
  all_vendors.[N].csvc_list.[N].csvc
    string    云产品ID
  all_vendors.[N].csvc_list.[N].source_list.[N].csvc_display
    string    云产品名称
  all_vendors.[N].csvc_list.[N].source_list.[N].csvc_help
    string    云产品描述
  all_vendors.[N].csvc_list.[N].source_list.[N].link
    string    链接
  all_vendors.[N].csvc_list.[N].source_list.[N].source_display
    string    日志名称
  all_vendors.[N].csvc_list.[N].source_list.[N].source_help
    string    日志描述
  config_statistics.account_num
    number    账号接入数量
  config_statistics.daily_traffic
    number    每日流量，单位：Byte
  config_statistics.log_num
    number    已接入日志数量
  config_statistics.product_all_num
    number    云产品总数量
  config_statistics.product_in_num
    number    接入云产品数量
  config_statistics.vendor_num
    number    云厂商数量
  data_list.[N].account_all_num
    number    接入账号总数量
  data_list.[N].account_successful_num
    number    成功接入账号数量
  data_list.[N].csvc
    string    云产品ID
  data_list.[N].datasets.[N].account_all_num
    number    接入账号总数量
  data_list.[N].datasets.[N].account_successful_num
    number    成功接入账号数量
  data_list.[N].datasets.[N].accounts.[N].account_id
    string    账号ID
  data_list.[N].datasets.[N].accounts.[N].last_log_date
    number    最近接入时间
  data_list.[N].datasets.[N].accounts.[N].log_count
    string    最近一小时接入数量
  data_list.[N].datasets.[N].accounts.[N].name
    string    账号名称
  data_list.[N].datasets.[N].accounts.[N].process_status
    string    接入状态
  data_list.[N].datasets.[N].accounts.[N].sink_msg
    string    错误信息
  data_list.[N].datasets.[N].alert
    boolean    自动转告警开关
  data_list.[N].datasets.[N].all_accounts
    boolean    是否接入已纳管的全量账号
  data_list.[N].datasets.[N].allow_alert
    boolean    能否开自动转告警
  data_list.[N].datasets.[N].dataspace_id
    string    数据空间ID
  data_list.[N].datasets.[N].dataspace_name
    string    数据空间名称
  data_list.[N].datasets.[N].enable
    string    开启状态
  data_list.[N].datasets.[N].last_active_time
    number    上次活跃时间
  data_list.[N].datasets.[N].limit
    string    限制
  data_list.[N].datasets.[N].new_account_auto_access
    boolean    新账号自动接入开关
  data_list.[N].datasets.[N].process_status
    string    日志的接入状态,可能的值为FAIL,DEFAULT,CREATING,SUCCESS,FAIL表示失败,DEFAULT表示待接入,CREATING表示接入中,SUCCESS表示成功
  data_list.[N].datasets.[N].reference.csvc_display
    string    云产品名称
  data_list.[N].datasets.[N].reference.csvc_help
    string    云产品描述
  data_list.[N].datasets.[N].reference.link
    string    链接
  data_list.[N].datasets.[N].reference.source_display
    string    日志名称
  data_list.[N].datasets.[N].reference.source_help
    string    日志描述
  data_list.[N].datasets.[N].region_id
    string    所属区域
  data_list.[N].datasets.[N].sink_msg
    string    错误信息
  data_list.[N].datasets.[N].source_id
    number    日志ID
  data_list.[N].datasets.[N].source_name
    string    日志名称
  data_list.[N].datasets.[N].target.pipe
    string    管道
  data_list.[N].datasets.[N].target.shards
    number    分片
  data_list.[N].datasets.[N].target.storage_mode
    string    存储模式
  data_list.[N].datasets.[N].target.ttl
    number    ttl时间
  data_list.[N].datasets.[N].type
    string    类型
  data_list.[N].datasets.[N].workspace_id
    string    工作空间ID
  data_list.[N].last_modified_time
    number    上次修改时间
  data_list.[N].log_all_num
    number    日志总数量
  data_list.[N].log_in_num
    number    接入日志数量
  data_list.[N].log_in_num_last_one_hour
    number    过去一个小时接入
  data_list.[N].process_status
    string    状态
  data_list.[N].vendor
    string    云厂商ID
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
  dataspace_id
    string    数据空间ID
  dataspace_name
    string    数据空间名称
  domain_id
    string    账号ID
  lts_sets.[N].config_id
    string    配置id
  lts_sets.[N].config_name
    string    配置名称
  lts_sets.[N].enable
    string    是否开启
  lts_sets.[N].log_group_id
    string    日志组Id
  lts_sets.[N].log_stream_id
    string    日志流ID
  lts_sets.[N].log_type
    string    日志类型
  lts_sets.[N].log_types.secm_lts_.[N]
    array<string>    类型前缀
  lts_sets.[N].lts_infos.[N].log_group_id
    string    日志组id
  lts_sets.[N].lts_infos.[N].log_group_name
    string    组名称
  lts_sets.[N].lts_infos.[N].streams.[N].log_stream_id
    string    日志流ID
  lts_sets.[N].lts_infos.[N].streams.[N].log_stream_name
    string    日志流名称
  lts_sets.[N].pipe_alias
    string    管道别名
  lts_sets.[N].type_prefix
    string    类型前缀
  project_id
    string    项目ID
  region_id
    string    所属region
  workspace_id
    string    工作空间 id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_vendors": [
    {
      "cloud_vendor": "SYSTEM",
      "csvc_list": [
        {
          "csvc": "hss",
          "source_list": [
            {
              "csvc_display": "主机告警",
              "csvc_help": "HSS主机的主机告警",
              "link": "hss.com",
              "source_display": "主机",
              "source_help": "HSS主机"
            }
          ]
        }
      ]
    }
  ],
  "config_statistics": {
    "account_num": 100,
    "daily_traffic": 1024,
    "log_num": 10,
    "product_all_num": 8,
    "product_in_num": 4,
    "vendor_num": 2
  },
  "data_list": [
    {
      "account_all_num": 100,
      "account_successful_num": 30,
      "csvc": "HSS",
      "datasets": [
        {
          "account_all_num": 20,
          "account_successful_num": 10,
          "accounts": [
            {
              "account_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
              "last_log_date": 1748355708341,
              "log_count": 20,
              "name": "h30043642",
              "process_status": "FAIL",
              "sink_msg": "Failed to access"
            }
          ],
          "alert": true,
          "all_accounts": true,
          "allow_alert": true,
          "enable": "ACTIVE",
          "last_active_time": 1748355708341,
          "new_account_auto_access": true,
          "process_status": "FAIL",
          "region_id": "region_c",
          "sink_msg": "Failed to access",
          "source_id": 101,
          "source_name": "hss-alarm",
          "target": {
            "pipe": "_sec_waf_access",
            "shards": 1,
            "ttl": 180
          },
          "workspace_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3"
        }
      ],
      "last_modified_time": 1748355708341,
      "log_all_num": 20,
      "log_in_num": 30,
      "log_in_num_last_one_hour": 10000,
      "process_status": "SUCCESS",
      "vendor": "SYSTEM"
    }
  ],
  "datasets": [
    {
      "csvc": "hss",
      "enable": 1,
      "is_region": 1,
      "reference": {
        "csvc_display": "主机安全",
        "csvc_help": "企业主机安全服务(Host Security Service,HSS)是提升主机整体安全性的服务",
        "link": "cloud.com/xxx",
        "source_display": "主机安全告警",
        "source_help": "记录主机安全的告警"
      },
      "source_id": 27,
      "source_name": "hss_alarm",
      "target": {
        "pipe": "_sec_hss_alarm",
        "shards": 1,
        "ttl": 180
      },
      "type": 1
    },
    {
      "csvc": "waf",
      "enable": 1,
      "is_region": 0,
      "reference": {
        "csvc_display": "web应用防火墙",
        "csvc_help": "Web应用防火墙(Web Application Firewall，WAF),通过对HTTP(S)请求进行检测，识别并阻断SQL注入、跨站脚本攻击、网页木马上传、命令/代码注入,文件包含,敏感文件访问,第三方应用漏洞攻击,CC攻击,恶意爬虫扫描,跨站请求伪造等攻击,保护Web服务安全稳定.",
        "link": "cloud.com/xxx",
        "source_display": "WAF访问日志",
        "source_help": "Web访问请求日志"
      },
      "source_id": 28,
      "source_name": "waf_access",
      "target": {
        "pipe": "_sec_waf_access",
        "shards": 1,
        "ttl": 180
      },
      "type": 1
    }
  ],
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "dataspace_name": "cloudlogs_2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
  "lts_sets": [
    {
      "config_name": "测试云服务日志",
      "enable": "ACTIVE",
      "log_group_id": "d5c78cea-7c53-467e-b17e-344f2370b8e9",
      "log_stream_id": "xxxx-cce5-46xxx89-8b8a-90d269f7db76",
      "log_type": "apig",
      "log_types": {
        "secm_lts_": [
          "apig"
        ]
      },
      "lts_infos": [
        {
          "log_group_id": "d5c78cea-7c53-467e-b17e-344f2370b8e9",
          "log_group_name": "aom-090-002",
          "streams": [
            {
              "log_stream_id": "xxxx-cce5-46xxx89-8b8a-90d269f7db76",
              "log_stream_name": "lts-xxxx-lmytest-0522-12"
            },
            {
              "log_stream_id": "7cdc28ce-xxxx-4f4b-9247-6edd42808f8a",
              "log_stream_name": "lts-topic-test001002"
            }
          ]
        },
        {
          "log_group_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
          "log_group_name": "lts-group-lmytest-0522-2",
          "streams": [
            {
              "log_stream_id": "xxxx-cce5-46xxx89-8b8a-90d269f7db76",
              "log_stream_name": "lts-xxxx-lmytest-0522-12"
            },
            {
              "log_stream_id": "7cdc28ce-xxxx-4f4b-9247-6edd42808f8a",
              "log_stream_name": "lts-topic-test001002"
            }
          ]
        }
      ],
      "pipe_alias": "测试",
      "type_prefix": "secm_lts_"
    }
  ],
  "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "region_id": "region_c",
  "workspace_id": "c22106ba-bede-453c-8488-b60c70bd6aed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

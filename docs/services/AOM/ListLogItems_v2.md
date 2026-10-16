# ListLogItems

该接口用于查询不同维度(例如集群、IP、应用等)下的日志内容，支持分页查询。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/als/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    日志接口调用方式,当值为"querylogs"时接口功能为查询日志内容。
  --category
    required    string    body    取值范围 app_log,node _log,custom_log 日志类型字段:app_log:应用日志 node_log:主机日志 custom_log:自定义配置路径日志。
  --endTime
    required    integer    body    搜索结束时间(UTC时间，毫秒级)。
  --searchKey.clusterId
    required    string    body    CCE集群ID。
  --startTime
    required    integer    body    搜索起始时间(UTC时间，毫秒级)。
  --hideSyslog
    optional    integer    body    取值范围 0、1 。搜索时是否隐藏系统日志，默认0为隐藏1为显示。
  --isDesc
    optional    boolean    body    标识按照lineNum升序查询还是降序查询。
    
    true：降序（lineNum由大到小：时间从新到老）。
    
    false：升序（lineNum由小到大：即时间从老到新）。
  --keyWord
    optional    string    body    1.支持关键词精确搜索。关键词指相邻两个分词符之间的单词。
    2.支持关键词模糊匹配搜索，例如输入“RROR”或“ERRO?”或“*ROR*”或“ERR*”或“ER*OR”。
    3.支持短语精确搜索，例如输入“Start to refresh alm Statistic”。
    4.支持关键词的“与”、“或”组合搜索。格式为“query&&logs”或“query||logs”。
    说明：
    当前默认分词符有
    
    , '";=()[]{}@&<>/:\n\t\r
  --lineNum
    optional    string    body    日志单行序列号第一次查询时不需要此参数，后续分页查询时需要使用可从上次查询的返回信息中获取.
  --pageSize/size
    optional    string    body    表示每次查询的日志条数不填时默认为5000，建议您设置为100。
    第一次查询时使用pageSize 后续分页查询时使用size。
  --searchKey.appName
    optional    string    body    应用名称。
  --searchKey.hostIP
    optional    string    body    日志所在虚拟机IP。
  --searchKey.nameSpace
    optional    string    body    CCE容器集群的命名空间。
  --searchKey.pathFile
    optional    string    body    日志文件名称。
  --searchKey.podName
    optional    string    body    容器实例名称。
  --type
    optional    string    body    表示此次查询为分页查询，第一次查询时不需要此参数，后续分页查询时需要使用。
```

## 请求示例

1. 执行 `hcloud AOM ListLogItems/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListLogItems/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": "value",
    "endTime": 1,
    "hideSyslog": 1,
    "isDesc": true,
    "keyWord": "value",
    "lineNum": "value",
    "pageSize/size": "value",
    "searchKey": {
      "appName": "value",
      "clusterId": "value",
      "hostIP": "value",
      "nameSpace": "value",
      "pathFile": "value",
      "podName": "value"
    },
    "startTime": 1,
    "type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "type": "value"
  }
}
```

```bash
hcloud AOM ListLogItems/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorCode
    string    响应码,SVCSTG_AMS_2000000代表正常返回。
  errorMessage
    string    响应信息描述。
  result
    string    查询结果元数据信息，包括返回总数及结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorCode": "SVCSTG.ALS.200.200",
  "errorMessage": "Query data success",
  "result": [
    {
      "data": [
        {
          "appName": "axxs0712",
          "category": "apx",
          "clusterId": "c6xxxx7c-54cd-11e8-8055-025xxx1e40",
          "collectTime": 153900000983,
          "containerName": "contsssner-0",
          "hostIP": "1xx.xxx.0.1xxx",
          "hostId": "c11xxxxx11-0000b-4925-bef4-d0xxxx9b0",
          "hostName": "1x2.168.0.xxx",
          "lineNum": "1xxx23xxxxxx2VW5xxxxxx0ZWdlcg==",
          "logContent": "warn:2018/10/09 06:57:01 helloworld.go:108: the main processis running now.",
          "logContentSize": null,
          "loghash": "4xxxxx0d40a83c17f262540xxxxxxxxfeaa30eb",
          "nameSpace": "default",
          "pathFile": "/xxx/xxx/xxx/xxx/xxx/xxx.trxe",
          "podName": "axxx12-7xxf884-qxxwp",
          "serviceID": ""
        }
      ],
      "total": 5000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListTableLogs

检索表日志

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --table_id
    required    string    path    表ID
  --workspace_id
    required    string    path    工作空间ID
  --limit
    required    integer    body    每页数量
  --query
    required    string    body    检索查询条件, 语法介绍请参考帮助文档。
  --from
    optional    integer    body    毫秒时间戳
  --offset
    optional    integer    body    页号
  --script_params.[N].key
    optional    string    body    键
  --script_params.[N].value
    optional    string    body    值
  --to
    optional    integer    body    毫秒时间戳
```

## 请求示例

1. 执行 `hcloud SecMaster ListTableLogs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListTableLogs/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "from": 1,
    "limit": 1,
    "offset": 1,
    "query": "value",
    "script_params": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "to": 1
  },
  "path": {
    "project_id": "value",
    "table_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ListTableLogs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  schema.[N].name
    string    字段名
  schema.[N].type
    string    **参数解释**:
    数据类型
    - boolean 布尔型
    - byte 字节型
    - short 短整型
    - integer 整型
    - long 长整型
    - float 单精度浮点型
    - half_float 半精度浮点型
    - scaled_float 缩放浮点型
    - double 双精度浮点型
    - keyword 关键字型
    - text 文本型
    - date 日期型
    - ip IP地址型
    - binary 二进制型
    - object 对象型
    - nested 嵌套型
    
    **约束限制**
    不涉及
    **取值范围**:
    - boolean
    - byte
    - short
    - integer
    - long
    - float
    - half_float
    - scaled_float
    - double
    - keyword
    - text
    - date
    - ip
    - binary
    - object
    - nested
    
    **默认值**
    不涉及
  schema.[N].alias
    string    字段别名
  datarows.[N].[N]
    array<string>    数据元素
  total
    integer    Total count of results
  size
    integer    Returned count of results
  results.[N].timestamp
    string    时间戳
  results.[N].data_source
    object    数据源
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datarows": [],
  "results": [],
  "schema": [
    {
      "name": "enterpriseProjectId",
      "type": "text"
    },
    {
      "name": "occurTime",
      "type": "long"
    },
    {
      "name": "hostUuid",
      "type": "text"
    },
    {
      "name": "cloudId",
      "type": "text"
    },
    {
      "name": "ipList",
      "type": "text"
    },
    {
      "name": "alarmCsn",
      "type": "text"
    },
    {
      "name": "__time",
      "type": "date"
    },
    {
      "name": "hostIp",
      "type": "text"
    },
    {
      "name": "alarmKey",
      "type": "text"
    },
    {
      "name": "region",
      "type": "text"
    },
    {
      "name": "projectId",
      "type": "text"
    },
    {
      "name": "hostName",
      "type": "text"
    },
    {
      "name": "severity",
      "type": "long"
    },
    {
      "name": "alarmVersion",
      "type": "text"
    },
    {
      "name": "agentUuid",
      "type": "text"
    },
    {
      "alias": "",
      "name": "dest_asset",
      "type": "text"
    },
    {
      "alias": "",
      "name": "ops",
      "type": "text"
    },
    {
      "alias": "",
      "name": "dest_asset.domain",
      "type": "text"
    },
    {
      "alias": "",
      "name": "appendInfo",
      "type": "text"
    }
  ],
  "size": 0,
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

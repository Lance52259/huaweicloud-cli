# ListSessions

查询实例节点会话。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/nodes/{{node_id}}/sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    节点ID。允许查询的节点如下：
    集群下面的 mongos节点以及
    副本集、单节点实例下面的所有节点。
  --cost_time
    optional    integer    query    运行时间，单位为 us。取空值表示查询所有的运行时间。也可根据当前业务需要进行配置，表示查询超出 cost_time 的会话。
  --limit
    optional    integer    query    查询记录数。取值范围[1, 20]，默认10 （表示返回10条数据）。
  --namespace
    optional    string    query    命名空间。取空值表示查询所有命名空间。也可根据当前业务进行指定。
  --offset
    optional    integer    query    索引位置，偏移量。
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --plan_summary
    optional    string    query    执行计划描述。取空值表示查询所有语句类型，也可指定执行计划，例如：
    COLLSCAN
    IXSCAN
    FETCH
    SORT
    LIMIT
    SKIP
    COUNT
    COUNT_SCAN
    TEXT
    PROJECTION 等
  --type
    optional    string    query    操作类型。取空值表示查询所有操作类型。也可指定操作类型，例如：
    none
    update
    insert
    query
    command
    getmore
    remove
    killcursors等
```

## 请求示例

1. 执行 `hcloud DDS ListSessions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListSessions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "cost_time": 1,
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "plan_summary": "value",
    "type": "value"
  }
}
```

```bash
hcloud DDS ListSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  sessions.[N].id
    string    会话ID。
  sessions.[N].active
    boolean    当前会话是否活跃。
    取值为“true”，表示活跃。
    取值为“false”，表示不活跃。
  sessions.[N].operation
    string    操作。
  sessions.[N].type
    string    操作类型。
  sessions.[N].cost_time
    string    运行时间，单位为 us。
  sessions.[N].plan_summary
    string    执行计划描述。
  sessions.[N].host
    string    主机。
  sessions.[N].client
    string    客户端地址。
  sessions.[N].description
    string    连接描述。
  sessions.[N].namespace
    string    命名空间。
  sessions.[N].db
    string    正在操作的数据库名称。
  sessions.[N].user
    string    用户名称。仅支持4.2及以上版本,如果无法显示该字段，请升级内核版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sessions": [
    {
      "active": true,
      "client": "172.16.41.233:50700",
      "cost_time": "25",
      "description": "conn20",
      "host": "host-172-16-27-182:8635",
      "id": "shard_1:7201646",
      "namespace": "admin.$cmd.aggregate",
      "operation": "{\"getMore\":4.9473050217983027E18,\"collection\":\"$cmd.aggregate\",\"batchSize\":101.0,\"lsid\":{\"id\":{\"$binary\":{\"base64\":\"9FhcBFVeTzafCH8BUZrLjQ\\=\\=\",\"subType\":\"03\"}},\"uid\":{\"$binary\":{\"base64\":\"O0CMtIVItQN4IsEOsJdrPL8s7jv5xwh5a/A5Qfvs2A8\\=\",\"subType\":\"00\"}}},\"$clusterTime\":{\"clusterTime\":{\"$timestamp\":{\"t\":1.614047961E9,\"i\":1.0}},\"signature\":{\"hash\":{\"$binary\":{\"base64\":\"HxUWu68VyfvQFivWjHQDdJj/3YQ\\=\",\"subType\":\"00\"}},\"keyId\":6.9312672235666801E18}},\"$client\":{\"driver\":{\"name\":\"PyMongo\",\"version\":\"3.6.1\"},\"os\":{\"type\":\"Linux\",\"name\":\"Linux\",\"architecture\":\"x86_64\",\"version\":\"4.18.0-147.5.1.0.h269.eulerosv2r9.x86_64\"},\"platform\":\"CPython 3.7.4.final.0\",\"mongos\":{\"host\":\"host-172-16-61-110:8635\",\"client\":\"127.0.0.1:33420\",\"version\":\"4.0.3\"}},\"$configServerState\":{\"opTime\":{\"ts\":{\"$timestamp\":{\"t\":1.614047961E9,\"i\":1.0}},\"t\":2.0}},\"$db\":\"admin\"}",
      "plan_summary": "COLLSCAN",
      "type": "getmore"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

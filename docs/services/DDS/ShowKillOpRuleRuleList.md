# ShowKillOpRuleRuleList

获取killOp规则列表。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/kill-op-rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“[查询实例列表和详情](x-wc://file=zh-cn_topic_0000001369935045.xml)”接口获取。如果未申请实例，可以调用“[创建实例](x-wc://file=zh-cn_topic_0000001369734929.xml)”接口创建。
  --limit
    optional    integer    query    查询个数上限值。
    - 取值范围: 1~100。
    - 不传该参数时，默认查询前100条信息。
  --namespaces
    optional    string    query    表命名空间。取值格式：库名.表名。
    - 可为空，表示不做限制。
    - 单独库名，表示对某个库下的所有集合生效。
    - 库名.表名，表示对具体库下的具体的集合生效。
  --offset
    optional    integer    query    索引位置，偏移量。
    
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。 取值必须为数字，不能为负数。
  --operation_types
    optional    string    query    Sql语句操作类型。 
    - insert，表示插入语句。 
    - update，表示更新语句。 
    - query，表示查询语句。 
    - command，表示命令语句。 
    - remove，表示删除语句。 
    - getmore，表示获取更多数据语句。
  --plan_summary
    optional    string    query    执行计划。 默认值空，表示不做限制。 
    - COLLSCAN。
    - SORT_KEY_GENERATOR。
    - SKIP。
    - LIMIT。
    - GEO_NEAR_2DSPHERE。
    - GEO_NEAR_2D。
    - AGGREGATE。
    - OR。
  --status
    optional    string    query    killOp规则状态。 
    - ENABLED，规则生效中。
    - DISABLED，规则禁用中。
```

## 请求示例

1. 执行 `hcloud DDS ShowKillOpRuleRuleList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ShowKillOpRuleRuleList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "namespaces": "value",
    "offset": 1,
    "operation_types": "value",
    "plan_summary": "value",
    "status": "value"
  }
}
```

```bash
hcloud DDS ShowKillOpRuleRuleList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].id
    string    killOp规则ID。
  rules.[N].operation_types
    string    Sql语句操作类型。 最多支持同时选择6种语句类型。同时选择多种类型时，匹配任意一种类型时规则生效。
    - insert，表示插入语句。 
    - update，表示更新语句。 
    - query，表示查询语句。 
    - command，表示命令语句。 
    - remove，表示删除语句。 
    - getmore，表示获取更多数据语句。
  rules.[N].status
    string    killOp规则状态。 
    - ENABLED，规则生效中。
    - DISABLED，规则禁用中。
  rules.[N].namespaces
    string    表命名空间。取值格式：库名.表名。同时配置多组信息时，匹配任意一组信息时规则生效
    - 目前仅支持配置一组信息
    - 可为空，表示不做限制。
    - 单独库名，表示对某个库下的所有集合生效。
    - 库名.表名，表示对具体库下的具体的集合生效。
  rules.[N].client_ips
    string    客户端连接IP。只支持IPV4。可为空，表示不做限制。最多支持配置5个IP。同时配置多个IP时，匹配任意一个IP时规则生效。
  rules.[N].plan_summary
    string    执行计划。 默认值空，表示不做限制。 
    - COLLSCAN。
    - SORT_KEY_GENERATOR。
    - SKIP。
    - LIMIT。
    - GEO_NEAR_2DSPHERE。
    - GEO_NEAR_2D。
    - AGGREGATE。
    - OR。
  rules.[N].max_concurrency
    integer    最大并发数。 取值： 不能为负数，可为空，默认为0，表示不做限制， 最小值为1， 最大值为100000。secs_running和max_concurrency不可同时为0。
  rules.[N].secs_running
    integer    单条操作最大运行时长。取值： 不能为负数，可为空，默认为0，表示不做限制。单位：s。最小值为2， 最大值为86400。secs_running和max_concurrency不可同时为0。
  rules.[N].node_type
    string    节点类型。 
    - mongos_shard，表示同时在mongos和shard节点生效。
    - mongos，表示只在集群mongos节点生效。
    - shard，表示只在集群shard节点生效。
    - replica，表示只在副本集节点生效。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "client_ips": [
        "172.168.201.144"
      ],
      "id": "f6f2cea4-ce40-4d4c-9d2f-61253d215811",
      "max_concurrency": 0,
      "namespaces": [
        "db.collections"
      ],
      "node_type": "replica",
      "operation_types": [
        "query",
        "insert"
      ],
      "plan_summary": "COLLSCAN",
      "secs_running": 5,
      "status": "ENABLED"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

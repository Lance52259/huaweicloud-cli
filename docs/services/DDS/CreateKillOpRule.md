# CreateKillOpRule

创建killOp规则。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/kill-op-rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“[查询实例列表和详情](x-wc://file=zh-cn_topic_0000001369935045.xml)”接口获取。如果未申请实例，可以调用“[创建实例](x-wc://file=zh-cn_topic_0000001369734929.xml)”接口创建。
  --node_type
    required    string    body    节点类型。 
    - mongos_shard，表示同时在mongos和shard节点生效。
    - mongos，表示只在集群mongos节点生效。
    - shard，表示只在集群shard节点生效。
    - replica，表示只在副本集节点生效。
  --operation_types.[N]
    required    array<string>    body    Sql语句操作类型。 最多支持同时选择6种语句类型。同时选择多种类型时，匹配任意一种类型时规则生效。
    - insert，表示插入语句。 
    - update，表示更新语句。 
    - query，表示查询语句。 
    - command，表示命令语句。 
    - remove，表示删除语句。 
    - getmore，表示获取更多数据语句。
  --client_ips.[N]
    optional    array<string>    body    客户端连接IP。只支持IPV4。可为空，表示不做限制。最多支持配置5个IP。同时配置多个IP时，匹配任意一个IP时规则生效。
  --max_concurrency
    optional    integer    body    最大并发数。 取值： 不能为负数，可为空，默认为0，表示不做限制， 最小值为1， 最大值为100000。secs_running和max_concurrency不可同时为0。
  --namespaces.[N]
    optional    array<string>    body    表命名空间。取值格式：库名.表名。同时配置多组信息时，匹配任意一组信息时规则生效。
    - 目前仅支持配置一组信息
    - 可为空，表示不做限制。
    - 单独库名，表示对某个库下的所有集合生效。
    - 库名.表名，表示对具体库下的具体的集合生效。
  --plan_summary
    optional    string    body    执行计划。 默认值空，表示不做限制。 
    - COLLSCAN。
    - SORT_KEY_GENERATOR。
    - SKIP。
    - LIMIT。
    - GEO_NEAR_2DSPHERE。
    - GEO_NEAR_2D。
    - AGGREGATE。
    - OR。
  --secs_running
    optional    integer    body    单条操作最大运行时长。可为空，默认为0，表示不做限制。单位：s。最小值为2， 最大值为86400。secs_running和max_concurrency不可同时为0。
```

## 请求示例

1. 执行 `hcloud DDS CreateKillOpRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS CreateKillOpRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_ips": [
      {}
    ],
    "max_concurrency": 1,
    "namespaces": [
      {}
    ],
    "node_type": "value",
    "operation_types": [
      {}
    ],
    "plan_summary": "value",
    "secs_running": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS CreateKillOpRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

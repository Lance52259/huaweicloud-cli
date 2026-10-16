# ShowDeploymentForm

根据解决方案模板名称或实例ID查询副本数、分片数、节点数

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/deployment-form`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --consistency
    optional    string    query    **参数解释**:
    事务一致性类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - strong
    - eventual
    
    **默认取值**:
    不涉及。
  --consistency_protocol
    optional    string    query    **参数解释**:
    副本一致性协议类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - quorum
    - paxos
    
    **默认取值**:
    不涉及。
  --engine_version
    optional    string    query    **参数解释**:
    引擎版本号。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --instance_id
    optional    string    query    实例ID。
  --solution
    optional    string    query    解决方案模板名称。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ShowDeploymentForm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowDeploymentForm --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "consistency": "value",
    "consistency_protocol": "value",
    "engine_version": "value",
    "instance_id": "value",
    "solution": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowDeploymentForm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  initial_node_num
    integer    初始节点数。
  solution
    string    解决方案模板名称。
  shard_num
    integer    分片数。
  replica_num
    integer    副本数。
  each_expand_nodes
    integer    **参数解释**:
    每次扩容的最小节点数。
    **取值范围**:
    不涉及。
  max_shard_count
    integer    **参数解释**:
    最大分片数。
    **取值范围**:
    不涉及。
  each_shard_num
    integer    **参数解释**:
    每分片节点数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "initial_node_num": 3,
  "replica_num": 3,
  "shard_num": 1,
  "solution": "triset"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

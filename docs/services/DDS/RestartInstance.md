# RestartInstance

重启实例的数据库服务。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/restart`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --target_id
    required    string    body    **参数解释：**
    待重启对象的ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    节点状态为正常时，不允许重启主节点。
    **取值范围：**
    - 重启整个实例时，取值为实例ID。
    - 重启集群实例shard或config组时取值为shard或config的组ID。
    - 重启单个节点时，取值为对应节点的节点ID。
    **默认取值：**
    不涉及。
  --is_force
    optional    boolean    body    **参数解释：**
    是否强制重启。
    **约束限制：**
    仅支持节点状态为异常时进行强制重启。只读节点暂不支持强制重启。
    **取值范围：**
    - true：表示异常节点进行强制重启。
    - false：表示进行正常重启。
    **默认取值：**
    false。
  --is_serial
    optional    boolean    body    **参数解释：**
    是否选择节点串行重启。
    **约束限制：**
    只支持副本集实例。
    **取值范围：**
    - true：表示节点串行重启。
    - false：表示节点并行重启。
    **默认取值：**
    false。
  --target_type
    optional    string    body    **参数解释：**
    待重启对象的类型。
    **约束限制：**
    重启集群实例下的节点或组时，该参数必选。
    - 重启mongos节点时，取值为“mongos”。
    - 重启shard组时，取值为“shard”。
    - 重启config组时，取值为“config”。
    - 重启实例（集群、副本集、单节点）时，不传该参数。
    **取值范围：**
    - mongos
    - shard
    - config
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDS RestartInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS RestartInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_force": true,
    "is_serial": true,
    "target_id": "value",
    "target_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS RestartInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释：**
    任务ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

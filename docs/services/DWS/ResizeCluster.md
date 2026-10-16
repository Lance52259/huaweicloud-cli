# ResizeCluster

扩容集群，亦可用于添加空闲节点。默认情况下：表示执行扩容操作。
通过create_node_only字段用以区分当前是**扩容**、**添加空闲节点**：
- true：仅添加空闲节点
- false：表示执行扩容操作

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --scale_out.count
    required    integer    body    **参数解释**：
    扩容节点数。
    **取值范围**：
    大于等于3。
  --auto_redistribute
    optional    boolean    body    **参数解释**：
    扩容完成后是否自动启动重分布，默认是。如果设置为false，扩容后不进行重分布，此时集群任务信息处于“待重分布”状态，无法进行其他操作。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：扩容后立即重分布。
    - false：扩容后不进行重分布，此时集群任务信息处于“待重分布”状态。
    
    **默认取值**：
    true
  --create_node_only
    optional    boolean    body    **参数解释**：
    当前是否仅添加空闲节点。
    **约束限制**：
    不涉及。
    **取值范围**：
    true：仅添加节点，如需扩容则需要单独操作
    false：添加节点并扩容集群
    **默认取值**：
    false
  --logical_cluster_name
    optional    string    body    **参数解释**：
    逻辑集群名字，扩容到逻辑集群时，需要填写。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --mode
    optional    string    body    **参数解释**：
    扩容模式，分为在线和离线。在线扩容过程中，支持数据增删改查及部分DDL语法，其余不支持的语法将会报错。在线扩容对业务影响更小，离线模式存在短暂的中断，数据库不可用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - insert：在线模式。
    - read-only：离线模式。
    
    **默认取值**：
    read-only
  --redis_conf.parallel_jobs
    optional    integer    body    **参数解释**：
    并行作业数量，默认4。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~200
    **默认取值**：
    4
  --redis_conf.redis_mode
    optional    string    body    **参数解释**：
    重分布模式，不同模式对业务影响不同，修改建议联系运维人员评估后再决定。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    online或onLine：在线模式。
    offline或offLine：离线模式。
    **默认取值**：
    offLine
  --scale_out.subnet_id
    optional    string    body    **参数解释**：
    子网ID。
    **取值范围**：
    同VPC下有效的子网ID。
  --waiting_for_killing
    optional    integer    body    **参数解释**：
    自动查杀作业等待时间。
    **约束限制**：
    guestAgent插件版本8.2.1及以上才支持。
    **取值范围**：
    30~1200
    **默认取值**：
    0，即不限制。
```

## 请求示例

1. 执行 `hcloud DWS ResizeCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ResizeCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_redistribute": true,
    "create_node_only": true,
    "logical_cluster_name": "value",
    "mode": "value",
    "redis_conf": {
      "parallel_jobs": 1,
      "redis_mode": "value"
    },
    "scale_out": {
      "count": 1,
      "subnet_id": "value"
    },
    "waiting_for_killing": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ResizeCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    **参数解释**：
    请求成功时的空白响应。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

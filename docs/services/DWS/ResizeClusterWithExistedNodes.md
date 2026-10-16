# ResizeClusterWithExistedNodes

从空闲节点扩容。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/resize-with-existed-nodes`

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
  --expand_with_existed_node
    required    boolean    body    **参数解释**：
    是否是使用已添加的空闲节点进行扩容。
    **约束限制**：
    不涉及。
    **取值范围**：
    true：使用空闲节点扩容
    false：不使用空闲节点扩容
    **默认取值**：
    false
  --scale_out.count
    required    integer    body    **参数解释**：
    扩容节点数。
    **取值范围**：
    大于等于3。
  --auto_redistribute
    optional    boolean    body    **参数解释**：
    扩容完成后是否自动启动重分布，默认true。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    true
  --force_backup
    optional    boolean    body    **参数解释**：
    是否强制备份。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --logical_cluster_name
    optional    string    body    **参数解释**：
    逻辑集群名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    非逻辑集群模式下该字段不填，逻辑集群模式下不传默认elastic_group。
    **默认取值**：
    elastic_group
  --mode
    optional    string    body    **参数解释**：
    扩容模式，不传默认离线read-only。
    **约束限制**：
    在线模式在大部分低版本集群不支持，请在联系运维人员确认后方才可用。
    **取值范围**：
    read-only：离线模式
    insert：在线模式
    **默认取值**：
    不涉及。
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
```

## 请求示例

1. 执行 `hcloud DWS ResizeClusterWithExistedNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ResizeClusterWithExistedNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_redistribute": true,
    "expand_with_existed_node": true,
    "force_backup": true,
    "logical_cluster_name": "value",
    "mode": "value",
    "redis_conf": {
      "parallel_jobs": 1,
      "redis_mode": "value"
    },
    "scale_out": {
      "count": 1,
      "subnet_id": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ResizeClusterWithExistedNodes --cli-profile=profileName --cli-jsonInput=request.json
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

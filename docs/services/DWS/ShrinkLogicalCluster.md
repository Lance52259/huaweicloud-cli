# ShrinkLogicalCluster

逻辑集群缩容，支持从逻辑集群中缩容、从弹性池中缩容。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/logical-clusters/{{logical_cluster_id}}/shrink`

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
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --logical_cluster_id
    required    string    path    **参数解释**：
    逻辑集群id。
    **约束限制**：
    必须是有效的dws逻辑集群ID。 
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --cluster_rings.[N].ring_hosts.[N].back_ip
    optional    string    body    **参数解释**：
    后端IP地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster_rings.[N].ring_hosts.[N].cpu_cores
    optional    integer    body    **参数解释**：
    主机CPU核数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster_rings.[N].ring_hosts.[N].disk_size
    optional    number    body    **参数解释**：
    主机磁盘大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster_rings.[N].ring_hosts.[N].host_name
    optional    string    body    **参数解释**：
    主机名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster_rings.[N].ring_hosts.[N].memory
    optional    number    body    **参数解释**：
    主机内存。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster_rings.[N].un_shrinkable_cluster_ring
    optional    boolean    body    **参数解释**：
    是否可以缩容。
    **约束限制**：
    不涉及。
    **取值范围**：
    false|true。
    **默认取值**：
    不涉及。
  --mode
    optional    string    body    **参数解释**：
    缩容模式。
    **约束限制**： 
    不涉及。
    **取值范围**：
    read-only：离线模式
    insert：在线模式
    **默认取值**： 
    insert
  --parallel_jobs
    optional    integer    body    **参数解释**：
    重分布并发配置数。
    **约束限制**： 
    不涉及。
    **取值范围**：
    1~200。
    **默认取值**： 
    4。
  --shrink_node_num
    optional    integer    body    **参数解释**：
    缩容节点个数。
    **约束限制**： 
    与cluster_rings缩容主机环信息两个参数任选其一，两者都存在，优先取cluster_rings缩容主机环信息参数。
    **取值范围**：
    不涉及。
    **默认取值**： 
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ShrinkLogicalCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ShrinkLogicalCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_rings": [
      {
        "ring_hosts": [
          {
            "back_ip": "value",
            "cpu_cores": 1,
            "disk_size": 1,
            "host_name": "value",
            "memory": 1
          }
        ],
        "un_shrinkable_cluster_ring": true
      }
    ],
    "mode": "value",
    "parallel_jobs": 1,
    "shrink_node_num": 1
  },
  "path": {
    "cluster_id": "value",
    "logical_cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ShrinkLogicalCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    不涉及。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "DWS.0000",
  "error_msg": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

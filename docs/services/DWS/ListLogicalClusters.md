# ListLogicalClusters

查询逻辑集群列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters`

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
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud DWS ListLogicalClusters --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logical_clusters.[N].logical_cluster_id
    string    **参数解释**：
    逻辑集群ID。
    **取值范围**：
    不涉及。
  logical_clusters.[N].logical_cluster_name
    string    **参数解释**：
    逻辑集群名称。
    **取值范围**：
    不涉及。
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].host_name
    string    **参数解释**：
    主机名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].back_ip
    string    **参数解释**：
    后端IP地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].cpu_cores
    integer    **参数解释**：
    主机CPU核数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].memory
    number    **参数解释**：
    主机内存。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].disk_size
    number    **参数解释**：
    主机磁盘大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  logical_clusters.[N].cluster_rings.[N].un_shrinkable_cluster_ring
    boolean    **参数解释**：
    是否可以缩容。
    **约束限制**：
    不涉及。
    **取值范围**：
    false|true。
    **默认取值**：
    不涉及。
  logical_clusters.[N].status
    string    **参数解释**：
    逻辑集群状态。
    **取值范围**：
    - Failed：失败。
    - Normal: 正常。
    - Unavailable：不可用。
    - Redistributing：重分布中。
    - Redistribute_failed：重分布失败。
    - Deleted：已删除。
  logical_clusters.[N].first_logical_cluster
    boolean    **参数解释**：
    是否为第一个逻辑集群。历史版本中第1个创建或者转换的逻辑集群不能删除，因为其中包含了一些系统视图。
    **取值范围**：
    不涉及。
  logical_clusters.[N].action_info.action_name
    string    **参数解释**：
    操作名称。
    **取值范围**：
    Create：创建逻辑集群
    Expand：扩容逻辑集群
    Restart：重启逻辑集群
    Delete：删除逻辑集群
    Shrink：缩容逻辑集群
    Grow：扩容逻辑集群
  logical_clusters.[N].action_info.progress
    integer    **参数解释**：
    操作进度，默认10。
    **取值范围**：
    0~100
  logical_clusters.[N].action_info.completed
    boolean    **参数解释**：
    操作是否完成。
    **取值范围**：
    不涉及。
  logical_clusters.[N].action_info.start_time
    string    **参数解释**：
    操作开始时间。
    **取值范围**：
    不涉及。
  logical_clusters.[N].action_info.end_time
    string    **参数解释**：
    操作结束时间。
    **取值范围**：
    不涉及。
  logical_clusters.[N].action_info.result
    string    **参数解释**：
    操作结果。默认为空字符串。
    **取值范围**：
    success：成功。
    failed：失败。
  logical_clusters.[N].action_info.logs
    string    **参数解释**：
    操作日志信息。
    **取值范围**：
    不涉及。
  logical_clusters.[N].edit_enable
    boolean    **参数解释**：
    是否允许编辑。
    **取值范围**：
    不涉及。
  logical_clusters.[N].restart_enable
    boolean    **参数解释**：
    是否允许重启。
    **取值范围**：
    不涉及。
  logical_clusters.[N].delete_enable
    boolean    **参数解释**：
    是否允许删除。
    **取值范围**：
    不涉及。
  logical_clusters.[N].add_to_elastic
    boolean    **参数解释**：
    是否允许弹性伸缩。
    **取值范围**：
    不涉及。
  logical_clusters.[N].mode
    string    **参数解释**：
    逻辑集群模式。
    **取值范围**：
    不涉及。
  logical_clusters.[N].waiting_for_killing
    integer    **参数解释**：
    作业等待时间。
    **取值范围**：
    不涉及。
  logical_clusters.[N].cluster_type
    string    **参数解释**：
    逻辑集群类型。
    **取值范围**：
    - createFromPlan：计划弹性。
    - createFromElastic：自动弹性。
  logical_clusters.[N].node_list.[N].id
    string    **参数解释**：
    节点实例ID。
    **取值范围**：
    不涉及。
  logical_clusters.[N].node_list.[N].name
    string    **参数解释**：
    节点实例名称。
    **取值范围**：
    不涉及。
  logical_clusters.[N].node_list.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    - ACTIVE：正常。
    - FAILED：不可用。
  logical_clusters.[N].node_list.[N].inst_type
    string    **参数解释**：
    节点类型。
    **取值范围**：
    - cn：协调节点。
    - dn：数据节点。
  count
    integer    **参数解释**：
    逻辑集群总数量。
    **取值范围**：
    不涉及。
  add_enable
    boolean    **参数解释**：
    作为互斥结果，如果集群内有其他运维操作，该值为false，此时不能添加逻辑集群。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "add_enable": true,
  "count": 1,
  "logical_clusters": [
    {
      "action_info": {
        "action_name": "Grow",
        "completed": true,
        "end_time": "2023-06-05T02:11:50Z",
        "logs": null,
        "progress": 100,
        "result": "success",
        "start_time": "2023-06-05T01:58:43Z"
      },
      "add_to_elastic": true,
      "cluster_rings": [
        {
          "ring_hosts": [
            {
              "back_ip": "172.16.73.90",
              "cpu_cores": 8,
              "disk_size": 800,
              "host_name": "host-172-16-20-246",
              "memory": 32
            },
            {
              "back_ip": "172.16.123.5",
              "cpu_cores": 8,
              "disk_size": 800,
              "host_name": "host-172-16-4-26",
              "memory": 32
            },
            {
              "back_ip": "172.16.92.175",
              "cpu_cores": 8,
              "disk_size": 800,
              "host_name": "host-172-16-43-90",
              "memory": 32
            }
          ],
          "un_shrinkable_cluster_ring": true
        }
      ],
      "cluster_type": null,
      "delete_enable": false,
      "edit_enable": true,
      "first_logical_cluster": false,
      "logical_cluster_id": "fa9d69a0-3814-4fb9-98df-d9f4f5ef53ca",
      "logical_cluster_name": "elastic_group",
      "mode": null,
      "restart_enable": true,
      "status": "Normal"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListClusterNodes

查询节点列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/nodes`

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
  --deleted
    optional    string    query    **参数解释**：
    是否被删除，字段已废弃。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --filter
    optional    string    query    **参数解释**：
    过滤字段内容。
    **约束限制**：
    不涉及。
    **取值范围**：
    当根据资源状态过滤时，可选如下值：
    - ALL：全部
    - INST：已使用
    - NODE：空闲
    当根据节点状态过滤时，可选如下值：
    - ALL：全部
    - CREATING：创建中
    - FREE：空闲可用
    - ACTIVE：可用
    - FAILED：不可用
    - UNKNOWN：未知
    - CREATE_FAILED：创建失败
    - DELETING：删除中
    - DELETE_FAILED：删除失败
    
    **默认取值**：
    null
  --filter_by
    optional    string    query    **参数解释**：
    过滤字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    instCreateType：根据资源状态过滤
    status：根据节点状态过滤
    **默认取值**：
    null
  --limit
    optional    integer    query    **参数解释**：
    分页查询，每页显示的条目数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    100
  --node_ids
    optional    array<string>    query    **参数解释**：
    节点ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --order
    optional    string    query    **参数解释**：
    排序：升序/降序。
    **约束限制**：
    不涉及。
    **取值范围**：
    asc：升序
    desc：降序
    **默认取值**：
    null
  --order_by
    optional    string    query    **参数解释**：
    排序字段。默认无序返回。
    **约束限制**：
    不涉及。
    **取值范围**：
    name：根据名称过滤
    **默认取值**：
    null
```

## 请求示例

1. 执行 `hcloud DWS ListClusterNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListClusterNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "deleted": "value",
    "filter": "value",
    "filter_by": "value",
    "limit": 1,
    "node_ids": [
      "value1"
    ],
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud DWS ListClusterNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_list.[N].id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  node_list.[N].name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  node_list.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    - CREATING：创建中。
    - FREE：空闲。
    - ACTIVE：正常。
    - FAILED：不可用。
    - CREATE_FAILED：创建失败。
    - DELETING：删除中。
    - FROZEN：冻结。
    - STOPPED：关机。
  node_list.[N].sub_status
    string    **参数解释**：
    节点子状态。
    **取值范围**：
    - READY：ECS已就绪。
    - PREPARED：软件已部署。
    - INITED：节点已正常。
    - CREATED：节点已监控。
  node_list.[N].spec
    string    **参数解释**：
    节点规格。
    **取值范围**：
    不涉及。
  node_list.[N].inst_create_type
    string    **参数解释**：
    实例创建类型。
    **取值范围**：
    - INST：已使用
    - NODE：空闲节点
  node_list.[N].alias_name
    string    **参数解释**：
    节点别名。
    **取值范围**：
    不涉及。
  node_list.[N].az_code
    string    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    集群节点总数。
    **取值范围**：
    大于0的整数。
  failed_count
    integer    **参数解释**：
    逻辑集群节点失败总数。一般为0。
    **取值范围**：
    大于等于0的整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "failed_count": 0,
  "node_list": [
    {
      "alias_name": null,
      "az_code": "cn-north-4c",
      "id": "16413746-258e-4a3c-bea9-8496fdbefde3",
      "inst_create_type": null,
      "name": "ty-default--BGy6PUIN-K-dws-cn-cn-2-1",
      "spec": "dws2.kc1.2xlarge",
      "status": "ACTIVE",
      "sub_status": "CREATED"
    },
    {
      "alias_name": null,
      "az_code": "cn-north-4c",
      "id": "46d8754b-3ed3-4b92-85b5-7479ef5b10ac",
      "inst_create_type": null,
      "name": "ty-default--BGy6PUIN-K-dws-cn-cn-1-1",
      "spec": "dws2.kc1.2xlarge",
      "status": "ACTIVE",
      "sub_status": "CREATED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

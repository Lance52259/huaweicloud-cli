# UpdateShrinkCluster

该接口用于集群对不同类型实例的个数以及存储容量进行缩容。包周期类型的集群不支持通过api进行指定节点类型缩容操作。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/extend/{{project_id}}/clusters/{{cluster_id}}/role/shrink`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待缩容的集群ID。
  --shrink.[N].reducedNodeNum
    required    integer    body    需要缩容的节点数量。
    
    - 对节点缩容后，请确保每个节点类型在每个AZ中的数量至少为1。
    
    - 关于跨AZ的集群，在不同AZ中同类型节点个数的差值要小于等于1。
    
    - 关于没有Master节点的集群，每次缩容的数据节点个数(包含冷数据节点和其他类型节点)要小于当前数据节点总数的一半，缩容后的数据节点个数要大于索引的最大副本个数。
    
    - 关于有Master节点的集群，每次缩容的Master节点个数要小于当前Master节点总数的一半，缩容后的Master节点个数必须是奇数且不小于3。
  --shrink.[N].type
    required    string    body    指定节点类型。
    - ess：数据节点。
    - ess-cold：冷数据节点。
    - ess-client：Client节点。
    - ess-master：Master节点。
  --agency_name
    optional    string    body    委托名称，委托给CSS服务，允许CSS调用您的其他云服务。
  --cluster_load_check
    optional    boolean    body    是否需要检查集群负载。
  --operation_type
    optional    string    body    操作类型。
```

## 请求示例

1. 执行 `hcloud CSS UpdateShrinkCluster/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateShrinkCluster/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "cluster_load_check": true,
    "operation_type": "value",
    "shrink": [
      {
        "reducedNodeNum": 1,
        "type": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateShrinkCluster/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

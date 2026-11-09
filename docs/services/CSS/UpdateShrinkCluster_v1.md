# UpdateShrinkCluster

该接口用于集群对不同类型实例的个数以及存储容量进行缩容。包周期类型的集群不支持通过api进行指定节点类型缩容操作。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/extend/{{project_id}}/clusters/{{cluster_id}}/role/shrink`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS UpdateShrinkCluster/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateShrinkCluster/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "cluster_load_check": true,
    "operation_type": "string",
    "shrink": [
      {
        "reducedNodeNum": 1,
        "type": "string"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS UpdateShrinkCluster/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

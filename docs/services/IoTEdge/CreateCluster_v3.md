# CreateCluster

应用服务器可调用此接口创建边缘集群。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_name
    required    string    body    集群名称
  --cluster_node_config.dmz_nodes.[N].node_ip
    optional    string    body    节点IP
  --cluster_node_config.dmz_nodes.[N].node_name
    optional    string    body    节点名称
  --cluster_node_config.dmz_vip
    optional    string    body    dmz区worker节点虚拟ip
  --cluster_node_config.interface_name
    optional    string    body    网卡名称
  --cluster_node_config.master_node_vip
    optional    string    body    master虚拟ip
  --cluster_node_config.master_nodes.[N].node_ip
    optional    string    body    节点IP
  --cluster_node_config.master_nodes.[N].node_name
    optional    string    body    节点名称
  --cluster_node_config.work_nodes.[N].node_ip
    optional    string    body    节点IP
  --cluster_node_config.work_nodes.[N].node_name
    optional    string    body    节点名称
  --cluster_type
    optional    string    body    集群类型
  --description
    optional    string    body    集群描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreateCluster/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateCluster/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_name": "test-cluster",
    "cluster_node_config": {
      "dmz_nodes": [
        {
          "node_ip": "string",
          "node_name": "string"
        }
      ],
      "dmz_vip": "string",
      "interface_name": "eth0",
      "master_node_vip": "string",
      "master_nodes": [
        {
          "node_ip": "string",
          "node_name": "string"
        }
      ],
      "work_nodes": [
        {
          "node_ip": "string",
          "node_name": "string"
        }
      ]
    },
    "cluster_type": "IoTEdge",
    "description": "this is a test cluster"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreateCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  cluster_id
    string    集群ID
  cluster_name
    string    集群名称
  description
    string    集群描述
  version
    string    边缘集群版本
  state
    string    边缘集群状态
  is_upgradeable
    boolean    是否可升级
  cluster_type
    string    集群类型
  cluster_addr
    string    集群地址
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "cluster_id": "123343534",
  "cluster_name": "test-cluster",
  "create_time": "string",
  "description": "this is a test cluster",
  "is_upgradeable": true,
  "state": "string",
  "update_time": "string",
  "version": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

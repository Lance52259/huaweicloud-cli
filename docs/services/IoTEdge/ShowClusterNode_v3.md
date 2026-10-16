# ShowClusterNode

应用服务器可调用此接口查询集群的节点详情。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/clusters/{{cluster_id}}/nodes/{{node_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    边缘集群ID
  --node_name
    required    string    path    节点名称
```

## 请求示例

```bash
hcloud IoTEdge ShowClusterNode/v3 --cli-profile=profileName --project_id=value --cluster_id=value --node_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    节点名称
  internal_ip
    string    节点ip
  hostname
    string    主机名
  allocatable.cpu
    integer    节点cpu，单位个
  allocatable.memory
    integer    节点内存，单位Byte
  allocatable.storage
    integer    磁盘，单位Byte
  allocatable.pods
    integer    容器pod数量
  capacity.cpu
    integer    节点cpu，单位个
  capacity.memory
    integer    节点内存，单位Byte
  capacity.storage
    integer    磁盘，单位Byte
  capacity.pods
    integer    容器pod数量
  allocated_resources.request.cpu
    integer    节点cpu，单位个
  allocated_resources.request.memory
    integer    节点内存，单位Byte
  allocated_resources.request.storage
    integer    磁盘，单位Byte
  allocated_resources.request.pods
    integer    容器pod数量
  allocated_resources.limit.cpu
    integer    节点cpu，单位个
  allocated_resources.limit.memory
    integer    节点内存，单位Byte
  allocated_resources.limit.storage
    integer    磁盘，单位Byte
  allocated_resources.limit.pods
    integer    容器pod数量
  status
    string    状态，Ready or NotReady
  architecture
    string    架构，amd64 or arm64
  labels.{*}
    string    map类型，key为string,value为string
  node_type
    string    节点类型
  kernel_version
    string    内核版本
  os_image
    string    操作系统版本
  container_runtime_version
    string    容器运行时版本
  kubernetes_version
    string    k8s版本
  create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "allocatable": {
    "cpu": 0,
    "memory": 0,
    "pods": 0,
    "storage": 0
  },
  "allocated_resources": {
    "limit": {
      "cpu": 0,
      "memory": 0,
      "pods": 0,
      "storage": 0
    },
    "request": {
      "cpu": 0,
      "memory": 0,
      "pods": 0,
      "storage": 0
    }
  },
  "architecture": "string",
  "capacity": {
    "cpu": 0,
    "memory": 0,
    "pods": 0,
    "storage": 0
  },
  "container_runtime_version": "string",
  "create_time": "string",
  "hostname": "string",
  "internal_ip": "string",
  "kernel_version": "string",
  "kubernetes_version": "string",
  "labels": {},
  "name": "string",
  "node_type": "string",
  "os_image": "string",
  "status": "Ready"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

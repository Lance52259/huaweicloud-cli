# ShowCluster

应用服务器可调用此接口查询边缘集群详情。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    边缘集群ID
```

## 请求示例

```bash
hcloud IoTEdge ShowCluster/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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
  os
    string    操作系统
  arch
    string    集群架构
  license.esn
    string    esn码
  license.expire_time
    string    超期时间
  license.grace_time
    string    宽限期
  resource_id
    string    资源id
  cluster_type
    string    集群类型
  kubernetes_version
    string    kubernetes版本
  license_status
    string    集群license状态
  cluster_addr
    string    集群地址
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "arch": "string",
  "cluster_id": "123343534",
  "cluster_name": "test-cluster",
  "cluster_type": "IoTEdge",
  "create_time": "string",
  "description": "this is a test cluster",
  "kubernetes_version": "v1.27.0",
  "license": {
    "esn": "54df65s1d65f4as3d131df32",
    "expire_time": "2025-09-26",
    "grace_time": "2025-09-26"
  },
  "os": "string",
  "resource_id": "string",
  "state": "string",
  "update_time": "string",
  "version": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# BindNode

绑定节点-专业版

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/resources/{{resource_id}}/bind`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id
  --node_id
    optional    string    body    资源所关联节点ID
```

## 请求示例

```bash
hcloud IoTEdge BindNode/v2 --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  resource_id
    string    资源ID
  type
    string    资源类型：industry|campus
  subsystem_count
    integer    对接的子系统数量
  resource_type
    string    CBC上注册的资源类型编码。
  resource_spec_type
    string    CBC上注册的资源类型编码。
  associated_edge_node_id
    string    关联的边缘节点ID
  associated_edge_node_name
    string    关联的边缘节点名称
  extend_params
    string    扩展开通参数。
  resource_size
    integer    资源容量大小，线性产品使用
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "associated_edge_node_id": "node-id-test",
  "associated_edge_node_name": "node-name-test",
  "extend_params": "string",
  "resource_id": "string",
  "resource_size": 2,
  "resource_spec_type": "iotedge.campus.100tps.1000device",
  "resource_type": "hws.resource.type.iotedge.campus",
  "subsystem_count": "50",
  "type": "industry"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

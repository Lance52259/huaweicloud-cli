# ShowKubernetesServiceInfo

查询容器Kubernetes服务详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/service/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    服务id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowKubernetesServiceInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    服务ID
  name
    string    服务名称
  endpoint_name
    string    端点名称
  namespace
    string    命名空间
  creation_timestamp
    integer    创建时间戳
  cluster_name
    string    集群名称
  labels
    string    标签
  type
    string    **参数解释**:
    服务类型（访问方式）
    **约束限制**:
    不涉及
    **取值范围**:
      - ClusterIP：仅内部可访问服务
      - NodePort：通过NodePort对外暴露服务
      - LoadBalancer：通过LoadBalancer对外暴露服务
    
    **默认取值**:
    不涉及
  cluster_ip
    string    集群IP
  selector
    string    选择器
  session_affinity
    string    会话亲和性
  service_port_list.[N].id
    string    ID
  service_port_list.[N].service_id
    string    关联服务 ID
  service_port_list.[N].name
    string    端口名
  service_port_list.[N].protocol
    string    服务协议
  service_port_list.[N].port
    integer    端口号
  service_port_list.[N].target_port
    string    后端容器端口
  service_port_list.[N].node_port
    integer    节点端口
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_ip": "10.247.69.251",
  "cluster_name": "glz-2451",
  "creation_timestamp": 1720765128000,
  "endpoint_name": "prometheus-operator",
  "id": "048fa7bd-xxxx-xxxx-xxxx-a2bf44ae8d65",
  "labels": "{\"app\":\"prometheus-operator\",\"app.kubernetes.io/managed-by\":\"Helm\",\"release\":\"cceaddon-cie-collector\"}",
  "name": "prometheus-operator",
  "namespace": "monitoring",
  "selector": "{\"app\":\"prometheus-operator\"}",
  "service_port_list": [
    {
      "id": "8cf93aff-xxxx-xxxx-xxxx-4e906c84b68f",
      "name": "http",
      "node_port": 10722,
      "port": 8080,
      "protocol": "TCP",
      "service_id": "048fa7bd-xxxx-xxxx-xxxx-a2bf44ae8d65",
      "target_port": "http"
    },
    {
      "id": "b509362b-xxxxx-xxxx-xxxx-53fefc664c5e",
      "name": "ready",
      "node_port": 10723,
      "port": 8081,
      "protocol": "TCP",
      "service_id": "048fa7bd-xxxx-xxxx-xxxx-a2bf44ae8d65",
      "target_port": "8081"
    }
  ],
  "session_affinity": "None",
  "type": "ClusterIP"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

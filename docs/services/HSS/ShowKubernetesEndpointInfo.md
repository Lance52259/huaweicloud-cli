# ShowKubernetesEndpointInfo

查询容器Kubernetes端点详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/endpoint/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    端点id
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
hcloud HSS ShowKubernetesEndpointInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    id
  name
    string    端点名称
  service_name
    string    服务名称
  namespace
    string    命名空间
  creation_timestamp
    integer    创建时间戳
  cluster_name
    string    集群名称
  labels
    string    标签
  association_service
    boolean    是否关联服务
  endpoint_pod_list.[N].id
    string    ID
  endpoint_pod_list.[N].endpoint_id
    string    关联端点ID
  endpoint_pod_list.[N].pod_ip
    string    pod IP
  endpoint_pod_list.[N].pod_name
    string    Pod名称
  endpoint_pod_list.[N].available
    boolean    是否可用
  endpoint_port_list.[N].id
    string    ID
  endpoint_port_list.[N].endpoint_id
    string    关联端点ID
  endpoint_port_list.[N].name
    string    端口名
  endpoint_port_list.[N].protocol
    string    服务协议
  endpoint_port_list.[N].port
    integer    端口号
  endpoint_port_list.[N].app_protocol
    string    应用协议
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "association_service": true,
  "cluster_name": "glz-2480",
  "creation_timestamp": 1720686822000,
  "endpoint_pod_list": [],
  "endpoint_port_list": [
    {
      "endpoint_id": "03eeade9-xxxx-xxxx-xxxx-fdf896b4aeb8",
      "name": "https",
      "port": 10451,
      "protocol": "TCP"
    }
  ],
  "id": "03eeade9-xxxx-xxxx-xxxx-fdf896b4aeb8",
  "labels": "{\"app\":\"proxy-exporter\",\"proxy-exporter\":\"metrics\",\"version\":\"v1\"}",
  "name": "proxy-exporter",
  "namespace": "kube-system",
  "service_name": "proxy-exporter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

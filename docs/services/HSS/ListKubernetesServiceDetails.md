# ListKubernetesServiceDetails

查询容器Kubernetes服务列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_name
    optional    string    query    集群名称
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
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --name
    optional    string    query    服务名称
  --namespace
    optional    string    query    命名空间
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ListKubernetesServiceDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListKubernetesServiceDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "namespace": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListKubernetesServiceDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    服务总数
  last_update_time
    integer    最近更新时间
  service_info_list.[N].id
    string    id
  service_info_list.[N].name
    string    服务名称
  service_info_list.[N].endpoint_name
    string    端点名称
  service_info_list.[N].namespace
    string    命名空间
  service_info_list.[N].creation_timestamp
    integer    创建时间戳
  service_info_list.[N].type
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
  service_info_list.[N].cluster_ip
    string    集群IP
  service_info_list.[N].cluster_name
    string    集群名称
  service_info_list.[N].cluster_type
    string    集群类型，包含以下几种：
    - k8s：原生集群
    - cce：CCE集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "last_update_time": 1744311874662,
  "service_info_list": [
    {
      "cluster_ip": "10.247.69.251",
      "cluster_name": "yescrypt",
      "cluster_type": "self_built_hw",
      "creation_timestamp": 1720765128000,
      "endpoint_name": "prometheus-operator",
      "id": "1aee3ca1-69f0-4390-a7e5-adcf90e4728f",
      "name": "proxy-exporter",
      "namespace": "monitoring",
      "type": "ClusterIP"
    }
  ],
  "total_num": 21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

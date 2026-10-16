# ListKubernetesEndpointDetails

查询容器Kubernetes端点列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/endpoints`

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
    optional    string    query    端点名称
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

1. 执行 `hcloud HSS ListKubernetesEndpointDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListKubernetesEndpointDetails --skeleton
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
hcloud HSS ListKubernetesEndpointDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    端点总数
  last_update_time
    integer    最近更新时间
  endpoint_info_list.[N].id
    string    id
  endpoint_info_list.[N].name
    string    端点名称
  endpoint_info_list.[N].service_name
    string    服务名称
  endpoint_info_list.[N].namespace
    string    命名空间
  endpoint_info_list.[N].creation_timestamp
    integer    创建时间戳
  endpoint_info_list.[N].cluster_name
    string    集群名称
  endpoint_info_list.[N].cluster_type
    string    集群类型，包含以下几种：
    - k8s：原生集群
    - cce：CCE集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
  endpoint_info_list.[N].association_service
    boolean    是否关联服务
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint_info_list": [
    {
      "association_service": true,
      "cluster_name": "glz-2480",
      "cluster_type": "cce",
      "creation_timestamp": 1720686822000,
      "id": "03eeade9-xxxx-xxxx-xxxx-fdf896b4aeb8",
      "name": "proxy-exporter",
      "namespace": "kube-system",
      "service_name": "proxy-exporter"
    }
  ],
  "last_update_time": 1721329281630,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

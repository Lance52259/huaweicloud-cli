# ListK8sPods

查询pod基本信息列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/pods`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_name
    optional    string    query    所属集群名称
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
  --namespace_name
    optional    string    query    命名空间名称
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --pod_name
    optional    string    query    pod名称
```

## 请求示例

1. 执行 `hcloud HSS ListK8sPods --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListK8sPods --skeleton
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
    "namespace_name": "value",
    "offset": 1,
    "pod_name": "value"
  }
}
```

```bash
hcloud HSS ListK8sPods --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    pod总数
  data_list.[N].pod_name
    string    pod名称
  data_list.[N].namespace_name
    string    命名空间名称
  data_list.[N].cluster_name
    string    所属集群
  data_list.[N].node_name
    string    所属节点名称
  data_list.[N].cpu
    string    CPU使用量
  data_list.[N].memory
    string    内存使用量
  data_list.[N].cpu_limit
    string    cpu限制
  data_list.[N].memory_limit
    string    内存限制
  data_list.[N].node_ip
    string    所属节点IP
  data_list.[N].pod_ip
    string    Pod IP
  data_list.[N].status
    string    Pod状态，包含以下几种
    -Pending：pod已被Kubernetes系统接受，但尚未创建一个或多个容器镜像
    -Running：pod已经绑定到一个节点，并且所有的容器都已经创建完毕
    -Succeeded：pod中的所有容器都已成功终止，不会重新启动
    -Failed：pod中的所有容器都已终止，并且至少有一个容器因故障而终止
    -Unknown：由于某种原因无法获取pod的状态，通常是由于与pod的主机通信时出错
  data_list.[N].create_time
    integer    创建时间
  data_list.[N].region_id
    string    regionId
  data_list.[N].id
    string    ID
  data_list.[N].cluster_id
    string    集群id
  data_list.[N].cluster_type
    string    集群类型，包含以下几种：
    - k8s：原生集群
    - cce：CCE集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
  pod_info_list.[N].pod_name
    string    实例名称
  pod_info_list.[N].namespace_name
    string    命名空间名称
  pod_info_list.[N].cluster_name
    string    所属集群
  pod_info_list.[N].cpu
    string    CPU使用量
  pod_info_list.[N].memory
    string    内存使用量
  pod_info_list.[N].cpu_limit
    string    cpu限制
  pod_info_list.[N].memory_limit
    string    内存限制
  pod_info_list.[N].pod_ip
    string    实例 IP
  pod_info_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    - closed：未防护。
    - opened：防护中。
    - protection_exception：防护异常。
    
    **默认取值**:
    不涉及
  pod_info_list.[N].detect_result
    string    Serverless安全检测结果，包含如下4种。
    - undetected ：未检测。
    - clean ：无风险。
    - risk ：有风险。
    - scanning ：检测中。
  pod_info_list.[N].status
    string    Pod状态，包含以下几种
    -Pending：pod已被Kubernetes系统接受，但尚未创建一个或多个容器镜像
    -Running：pod已经绑定到一个节点，并且所有的容器都已经创建完毕
    -Succeeded：pod中的所有容器都已成功终止，不会重新启动
    -Failed：pod中的所有容器都已终止，并且至少有一个容器因故障而终止
    -Unknown：由于某种原因无法获取pod的状态，通常是由于与pod的主机通信时出错
  pod_info_list.[N].create_time
    integer    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "43411c30-450b-11f0-a624-0255ac1001b7",
      "cluster_name": "hss-baseline-mww",
      "cluster_type": "cce",
      "create_time": 1753227292000,
      "id": "1d72f695-2bce-48b7-8576-c8e427cc08b7",
      "namespace_name": "kube-system",
      "node_ip": "192.168.0.50",
      "node_name": "192.168.0.50",
      "pod_ip": "10.0.2.131",
      "pod_name": "node-problem-controller-667894bc4-nz5xj",
      "region_id": "cn-north-7",
      "status": "Running"
    }
  ],
  "total_num": 107
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

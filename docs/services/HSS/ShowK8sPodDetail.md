# ShowK8sPodDetail

查询pod详细信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/{{pod_name}}/pod/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pod_name
    required    string    path    pod名称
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
hcloud HSS ShowK8sPodDetail --cli-profile=profileName --project_id=value --pod_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pod_name
    string    pod名称
  namespace_name
    string    命名空间名称
  cluster_name
    string    所属集群
  node_name
    string    所属节点名称
  label
    string    标签
  cpu
    string    CPU使用量
  memory
    string    内存使用量
  cpu_limit
    string    cpu限制
  memory_limit
    string    内存限制
  node_ip
    string    所属节点IP
  pod_ip
    string    Pod IP
  status
    string    Pod状态，包含以下几种
    -Pending：pod已被Kubernetes系统接受，但尚未创建一个或多个容器镜像
    -Running：pod已经绑定到一个节点，并且所有的容器都已经创建完毕
    -Succeeded：pod中的所有容器都已成功终止，不会重新启动
    -Failed：pod中的所有容器都已终止，并且至少有一个容器因故障而终止
    -Unknown：由于某种原因无法获取pod的状态，通常是由于与pod的主机通信时出错
  create_time
    integer    创建时间
  containers.[N].id
    string    **参数解释**:
    ID
    **取值范围**:
    字符长度0-255位
  containers.[N].region_id
    string    **参数解释**:
    区域
    **取值范围**:
    字符长度0-255位
  containers.[N].container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度0-255位
  containers.[N].container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度0-255位
  containers.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-255位
  containers.[N].status
    string    **参数解释**:
    容器状态
    **取值范围**:
    - Running：运行中。
    - Terminated：终止。
    - Waiting：等待。
  containers.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    取值0-4071095999000
  containers.[N].cpu_limit
    string    **参数解释**:
    cpu限制
    **取值范围**:
    字符长度0-64位
  containers.[N].memory_limit
    string    **参数解释**:
    内存限制
    **取值范围**:
    字符长度0-64位
  containers.[N].restart_count
    integer    **参数解释**:
    重启次数
    **取值范围**:
    取值0-20
  containers.[N].pod_name
    string    **参数解释**:
    所属pod名称
    **取值范围**:
    字符长度0-64位
  containers.[N].cluster_name
    string    **参数解释**:
    所属集群
    **取值范围**:
    字符长度0-64位
  containers.[N].cluster_id
    string    **参数解释**:
    集群id
    **取值范围**:
    字符长度0-64位
  containers.[N].cluster_type
    string    **参数解释**:
    集群类型
    **取值范围**:
    - k8s：原生集群。
    - cce：CCE集群。
    - ali：阿里云集群。
    - tencent：腾讯云集群。
    - azure：微软云集群。
    - aws：亚马逊集群。
    - self_built_hw：华为云自建集群。
    - self_built_idc：IDC自建集群。
  containers.[N].risky
    boolean    **参数解释**:
    是否有风险
    **取值范围**:
    true和false，true代表有风险，false代表无风险
  containers.[N].low_risk
    integer    **参数解释**:
    低危风险数量
    **取值范围**:
    取值0-2147483647
  containers.[N].medium_risk
    integer    **参数解释**:
    中危风险数量
    **取值范围**:
    取值0-2147483647
  containers.[N].high_risk
    integer    **参数解释**:
    高危风险数量
    **取值范围**:
    取值0-2147483647
  containers.[N].fatal_risk
    integer    **参数解释**:
    致命风险数量
    **取值范围**:
    取值0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_name": "glz-2451",
  "containers": [
    {
      "cluster_id": "a03efb0c-xxxx-xxxx-xxxx-0255ac100b0b",
      "cluster_name": "glz-2451",
      "cluster_type": "cce",
      "container_id": "b9e0fc15f74ccff251736c3e091f57b239b4d1ee25da615e1000e59aef54c98f",
      "container_name": "webhook",
      "cpu_limit": "2",
      "create_time": 1720916341000,
      "fatal_risk": 0,
      "high_risk": 0,
      "id": "66a9f98c-xxxx-xxxx-xxxx-37f99fbed435",
      "image_name": "hwofficial/local-dns-admission-controller:1.6.8",
      "low_risk": 0,
      "medium_risk": 0,
      "memory_limit": "2Gi",
      "pod_name": "node-local-dns-admission-controller-678d87b4cc-78qqt",
      "region_id": "cn-north-7",
      "restart_count": 0,
      "risky": true,
      "status": "Running"
    }
  ],
  "cpu": "1",
  "cpu_limit": "2",
  "create_time": 1720916013000,
  "label": "{\"release\":\"cceaddon-node-local-dns\",\"pod-template-hash\":\"678d87b4cc\",\"k8s-app\":\"node-local-dns-admission-controller\"}",
  "memory": "1Gi",
  "memory_limit": "2Gi",
  "namespace_name": "kube-system",
  "node_ip": "192.168.1.18",
  "node_name": "192.168.1.18",
  "pod_ip": "192.168.1.166",
  "pod_name": "node-local-dns-admission-controller-678d87b4cc-78qqt",
  "status": "Running"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

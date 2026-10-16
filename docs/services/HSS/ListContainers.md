# ListContainers

查询容器基本信息列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_container
    optional    boolean    query    **参数解释**:
    是否是集群纳管的容器
    **约束限制**:
    不涉及
    **取值范围**:
      - true：是集群纳管的容器。
      - false：不是集群纳管的容器。
    **默认取值**:
    false
  --container_name
    optional    string    query    **参数解释**:
    容器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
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
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-2000000
    **默认取值**:
    0
  --pod_name
    optional    string    query    **参数解释**:
    所属Pod名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListContainers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListContainers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_container": true,
    "container_name": "value",
    "enterprise_project_id": "value",
    "image_name": "value",
    "limit": 1,
    "offset": 1,
    "pod_name": "value"
  }
}
```

```bash
hcloud HSS ListContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    容器总数
    **取值范围**:
    取值0-2147483647
  last_update_time
    integer    **参数解释**:
    最近更新时间
    **取值范围**:
    取值0-4071095999000
  data_list.[N].id
    string    **参数解释**:
    ID
    **取值范围**:
    字符长度0-255位
  data_list.[N].region_id
    string    **参数解释**:
    区域
    **取值范围**:
    字符长度0-255位
  data_list.[N].container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度0-255位
  data_list.[N].container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度0-255位
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-255位
  data_list.[N].status
    string    **参数解释**:
    容器状态
    **取值范围**:
    - Running：运行中。
    - Terminated：终止。
    - Waiting：等待。
  data_list.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    取值0-4071095999000
  data_list.[N].cpu_limit
    string    **参数解释**:
    cpu限制
    **取值范围**:
    字符长度0-64位
  data_list.[N].memory_limit
    string    **参数解释**:
    内存限制
    **取值范围**:
    字符长度0-64位
  data_list.[N].restart_count
    integer    **参数解释**:
    重启次数
    **取值范围**:
    取值0-20
  data_list.[N].pod_name
    string    **参数解释**:
    所属pod名称
    **取值范围**:
    字符长度0-64位
  data_list.[N].cluster_name
    string    **参数解释**:
    所属集群
    **取值范围**:
    字符长度0-64位
  data_list.[N].cluster_id
    string    **参数解释**:
    集群id
    **取值范围**:
    字符长度0-64位
  data_list.[N].cluster_type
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
  data_list.[N].risky
    boolean    **参数解释**:
    是否有风险
    **取值范围**:
    true和false，true代表有风险，false代表无风险
  data_list.[N].low_risk
    integer    **参数解释**:
    低危风险数量
    **取值范围**:
    取值0-2147483647
  data_list.[N].medium_risk
    integer    **参数解释**:
    中危风险数量
    **取值范围**:
    取值0-2147483647
  data_list.[N].high_risk
    integer    **参数解释**:
    高危风险数量
    **取值范围**:
    取值0-2147483647
  data_list.[N].fatal_risk
    integer    **参数解释**:
    致命风险数量
    **取值范围**:
    取值0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "352f4ef1-ce57-11ee-8cb3-0255ac100b0f",
      "cluster_name": "glz-hss",
      "cluster_type": "cce",
      "container_id": "d7354abc9c18c68ab3e48e3481624125e415766b6d03eefc5770ff70c5391c8d",
      "container_name": "node-exporter",
      "cpu_limit": "500m",
      "create_time": 1708453039000,
      "fatal_risk": 0,
      "high_risk": 0,
      "id": "xxxxx",
      "image_name": "official/node-exporter:3.9.5",
      "low_risk": 0,
      "medium_risk": 0,
      "memory_limit": "1Gi",
      "pod_name": "node-exporter-l4m75",
      "region_id": "cn-north-4",
      "restart_count": 0,
      "risky": false,
      "status": "Running"
    }
  ],
  "last_update_time": 1710097200019,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

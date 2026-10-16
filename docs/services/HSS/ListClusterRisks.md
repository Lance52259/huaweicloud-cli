# ListClusterRisks

查询集群风险列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/cluster/risks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    集群id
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
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --risk_category
    optional    string    query    风险分类，包含如下：
      - control_plane：控制平面
      - access_control：访问控制
      - network：网络
      - workload：工作负载
      - secrets：密钥管理
      - node_escape：节点逃逸
  --risk_level
    optional    string    query    风险程度，包含如下
      - high ：高危
      - medium ：中危
      - low ：低危
      - tips ：提示
  --risk_name
    optional    string    query    风险名称
  --risk_status
    optional    string    query    风险状态，包含如下，该字段不传值则查询全部数据：
      - risky：有风险
  --risk_type
    optional    string    query    风险类型，包含如下
      - risk_assessment : 风险评估
      - benchmark ：安全合规
```

## 请求示例

1. 执行 `hcloud HSS ListClusterRisks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListClusterRisks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "risk_category": "value",
    "risk_level": "value",
    "risk_name": "value",
    "risk_status": "value",
    "risk_type": "value"
  }
}
```

```bash
hcloud HSS ListClusterRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    集群风险列表数量
  data_list.[N].risk_id
    string    风险id
  data_list.[N].risk_name
    string    风险名称
  data_list.[N].cluster_id
    string    集群id
  data_list.[N].cluster_name
    string    集群名称
  data_list.[N].risk_level
    string    风险程度，包含如下
      - high ：高危
      - medium ：中危
      - low ：低危
      - tips ：提示
  data_list.[N].risk_category
    string    风险分类，包含如下：
      - control_plane：控制平面
      - access_control：访问控制
      - network：网络
      - workload：工作负载
      - secrets：密钥管理
      - node_escape：节点逃逸
  data_list.[N].risk_num
    integer    风险数量
  data_list.[N].last_scan_time
    integer    最近一次扫描时间
  data_list.[N].description
    string    风险描述
  data_list.[N].remediation
    string    风险的处置建议
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "4axxxxf3-6xxc-4xxc-9xx3-099xxxxxx4c2",
      "cluster_name": "my-cluster",
      "description": "some risk description.",
      "last_scan_time": 1745311451000,
      "remediation": "some risk remediation.",
      "risk_category": "access_control",
      "risk_id": "C-0035",
      "risk_level": "high",
      "risk_name": "RBAC enabled",
      "risk_num": 7
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

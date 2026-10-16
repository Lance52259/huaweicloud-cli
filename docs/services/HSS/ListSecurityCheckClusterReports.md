# ListSecurityCheckClusterReports

查询集群的安全体检报告列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/security-check/containers/cluster-reports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_category
    optional    string    query    **参数解释**：
    集群类型
    **约束限制**：
    不涉及
    **取值范围**：
    - CCE：CCE Standard集群
    - Turbo：CCE Turbo集群
    
    **默认取值**：
    不涉及
  --cluster_id
    optional    string    query    **参数解释**：
    集群ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
    不涉及
  --cluster_name
    optional    string    query    **参数解释**：
    集群名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**：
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
  --severity
    optional    string    query    **参数解释**：
    风险级别
    **约束限制**：
    不涉及
    **取值范围**：
    - Security：无风险
    - Insecurity：有风险
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListSecurityCheckClusterReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSecurityCheckClusterReports --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_category": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "severity": "value"
  }
}
```

```bash
hcloud HSS ListSecurityCheckClusterReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    集群总数
    **取值范围**：
    不涉及
  data_list.[N].report_id
    string    **参数解释**：
    体检报告ID
    **取值范围**：
    不涉及
  data_list.[N].cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    不涉及
  data_list.[N].cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    不涉及
  data_list.[N].cluster_category
    string    **参数解释**：
    集群类型
    **取值范围**：
    - CCE：CCE Standard集群
    - Turbo：CCE Turbo集群
  data_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**：
    - Security：无风险
    - Insecurity：有风险
  data_list.[N].local_image_vul_num
    integer    **参数解释**：
    本地镜像漏洞风险数量
    **取值范围**：
    不涉及
  data_list.[N].risk_config_num
    integer    **参数解释**：
    基线风险数量
    **取值范围**：
    不涉及
  data_list.[N].privileged_container_num
    integer    **参数解释**：
    特权容器告警数量
    **取值范围**：
    不涉及
  data_list.[N].scan_time
    integer    **参数解释**：
    最新检测时间
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_category": "CCE",
      "cluster_id": "43411c30-450b-11f0-a624-0251b7",
      "cluster_name": "clusterName",
      "local_image_vul_num": 1,
      "privileged_container_num": 0,
      "report_id": "288d4f2e-8c4e-438a-8c14-be350a",
      "risk_config_num": 0,
      "scan_time": 1755505273836,
      "severity": "Insecurity"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

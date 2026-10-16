# ListIacFileRisks

获取iac文件风险列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/iac/file/risks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_id
    required    string    query    **参数解释**:
    文件ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    
    **默认取值**:
    不涉及
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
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
  --risk_category
    optional    string    query    **参数解释**:
    风险分类
    **约束限制**:
    不涉及
    **取值范围**:
    k8s yaml的风险分类，包含如下：
      - control_plane：控制平面
      - access_control：访问控制
      - network：网络
      - workload：工作负载
      - secrets：密钥管理
      - node_escape：节点逃逸
    
    **默认取值**:
    不涉及
  --risk_level
    optional    string    query    **参数解释**:
    风险程度
    **约束限制**:
    不涉及
    **取值范围**:
    - high ：高危
    - medium ：中危
    - low ：低危
    - tips ：提示
    
    **默认取值**:
    不涉及
  --risk_name
    optional    string    query    风险名称
```

## 请求示例

1. 执行 `hcloud HSS ListIacFileRisks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListIacFileRisks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_id": "value",
    "limit": 1,
    "offset": 1,
    "risk_category": "value",
    "risk_level": "value",
    "risk_name": "value"
  }
}
```

```bash
hcloud HSS ListIacFileRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    IAC文件风险列表总数
  data_list.[N].risk_id
    string    风险id
  data_list.[N].rule_id
    string    风险检测规则id
  data_list.[N].risk_name
    string    风险名称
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
  data_list.[N].build_instruction
    string    存在风险的构建指令
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "build_instruction": "some build instruction",
      "description": "some risk description.",
      "last_scan_time": 1745311451000,
      "remediation": "some risk remediation.",
      "risk_category": "access_control",
      "risk_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
      "risk_level": "high",
      "risk_name": "RBAC enabled",
      "risk_num": 7,
      "rule_id": "C-0035"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

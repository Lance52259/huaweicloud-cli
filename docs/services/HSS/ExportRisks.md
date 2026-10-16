# ExportRisks

导出集群环境安全相关信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/cluster/risk/export-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --export_size
    required    integer    query    **参数解释**:
    导出数据条数
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及
  --risk_type
    required    string    query    **参数解释**:
    风险类型
    **约束限制**:
    不涉及
    **取值范围**:
    - iac_risk: IaC风险。
    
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
  --export_headers.[N].[N]
    required    array<string>    body    **参数解释**:
    表头信息的key或者是表头名
    **取值范围**:
    字符长度1-256位
  --iac_items.file_id_list.[N]
    optional    array<string>    body    **参数解释**:
    文件ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --iac_items.file_name
    optional    string    body    **参数解释**:
    文件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --iac_items.file_type
    optional    string    body    **参数解释**:
    文件类型
    **约束限制**:
    不涉及
    **取值范围**:
    - dockerfile：Dockerfile文件。
    - k8s_yaml：k8s yaml文件。
    
    **默认取值**:
    不涉及
  --iac_items.risky
    optional    boolean    body    **参数解释**:
    是否有风险
    **约束限制**:
    不涉及
    **取值范围**:
    - true：有风险。
    - false：无风险。
    
    **默认取值**:
    不涉及
  --iac_items.scan_type
    optional    string    body    **参数解释**:
    扫描方式
    **约束限制**:
    不涉及
    **取值范围**:
    - manual_scan：手动扫描。
    - cicd_scan：cicd扫描。
    
    **默认取值**:
    manual_scan
```

## 请求示例

1. 执行 `hcloud HSS ExportRisks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportRisks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "export_headers": [
      {}
    ],
    "iac_items": {
      "file_id_list": [
        {}
      ],
      "file_name": "value",
      "file_type": "value",
      "risky": true,
      "scan_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1,
    "risk_type": "value"
  }
}
```

```bash
hcloud HSS ExportRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    任务ID
    **取值范围**：
    字符长度1-64位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "b02cdc6b-aeed-4232-911f-3e4e2a2d991a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

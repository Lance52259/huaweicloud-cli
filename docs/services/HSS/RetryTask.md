# RetryTask

重新运行任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/common/tasks/{{task_id}}/retry`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    **参数解释**：
    任务id
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-64位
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
  --task_type
    required    string    body    **参数解释**：
    任务类型
    **约束限制**:
    必填
    **取值范围**:
    - cluster_scan：集群扫描。
    
    **默认取值**:
    不涉及
  --cluster_scan_info.cluster_info_list.[N].cluster_id
    optional    string    body    **参数解释**:
    集群id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --cluster_scan_info.cluster_info_list.[N].scan_type_list.[N]
    optional    array<string>    body    **参数解释**：
    扫描项类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cluster_vul：集群漏洞。
    - risk_assessment：风险评估。
    - benchmark：安全合规。
    
    **默认取值**:
    不涉及
  --cluster_scan_info.range_type
    optional    string    body    **参数解释**：
    重新扫描的范围
    **约束限制**:
    必填
    **取值范围**:
    - all_failed_cluster：任务下所有扫描失败的集群。
    - specific_cluster：任务下指定扫描失败的集群。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS RetryTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS RetryTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_scan_info": {
      "cluster_info_list": [
        {
          "cluster_id": "value",
          "scan_type_list": [
            {}
          ]
        }
      ],
      "range_type": "value"
    },
    "task_type": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS RetryTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

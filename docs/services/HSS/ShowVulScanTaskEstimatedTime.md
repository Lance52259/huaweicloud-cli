# ShowVulScanTaskEstimatedTime

查询漏洞扫描的预估时间。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vulnerability/scan/task/estimated-time`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --agent_ids.[N]
    optional    array<string>    body    **参数解释**:
    待检测的agent列表
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --manual_scan_type.[N]
    optional    array<string>    body    **参数解释**:
    漏洞手动检测类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：紧急漏洞
    
    **默认取值**:
    不涉及
  --range_type
    optional    string    body    **参数解释**:
    检测的主机范围
    **约束限制**:
    不涉及
    **取值范围**:
    - all_host：全部主机
    - specific_host：部分主机
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowVulScanTaskEstimatedTime --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowVulScanTaskEstimatedTime --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_ids": [
      {}
    ],
    "manual_scan_type": [
      {}
    ],
    "range_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ShowVulScanTaskEstimatedTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  queue_time
    integer    **参数解释**：
    执行漏洞扫描需要排队等待的时间，单位为分钟
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-9223372036854775807
    **默认取值**：
    不涉及
  run_time
    integer    **参数解释**:
    本次任务执行需要的时间，单位为分钟
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-9223372036854775807
    **默认取值**：
    不涉及
  total_time
    integer    **参数解释**:
    从现在到任务结束需要的总时间，单位为分钟
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-9223372036854775807
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "queue_time": 147483647,
  "run_time": 147483647,
  "total_time": 147483647
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

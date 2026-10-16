# ListSecGuardList

分页查询制品安全扫描任务列表，包含扫描制品数量、漏洞数量、病毒文件数量和恶意代码文件数量等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/sec-guard/task/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --date
    optional    integer    query    **参数解释**:
    查询多少天内的任务。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    1。
  --page_no
    optional    integer    query    **参数解释**:
    分页查询的页数。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1，最大值2147483647。
    **默认取值**:
    1
  --page_size
    optional    integer    query    **参数解释**:
    分页查询的每页数据量。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1，最大值100。
    **默认取值**:
    10
```

## 请求示例

```bash
hcloud CodeArtsArtifact ListSecGuardList --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.task
    integer    **参数解释**:
    扫描次数。
    **取值范围**:
    不涉及。
  result.artifact
    integer    **参数解释**:
    扫描制品数。
    **取值范围**:
    不涉及。
  result.opensource.critical
    integer    **参数解释**:
    危急漏洞数。
    **取值范围**:
    不涉及。
  result.opensource.high
    integer    **参数解释**:
    高危漏洞数。
    **取值范围**:
    不涉及。
  result.opensource.medium
    integer    **参数解释**:
    中危漏洞数。
    **取值范围**:
    不涉及。
  result.opensource.low
    integer    **参数解释**:
    低危漏洞数。
    **取值范围**:
    不涉及。
  result.virus
    integer    **参数解释**:
    病毒文件数。
    **取值范围**:
    不涉及。
  result.malware.high
    integer    **参数解释**:
    高危恶意代码文件数。
    **取值范围**:
    不涉及。
  result.malware.medium
    integer    **参数解释**:
    中危恶意代码文件数。
    **取值范围**:
    不涉及。
  result.malware.low
    integer    **参数解释**:
    低危恶意代码文件数。
    **取值范围**:
    不涉及。
  result.total
    integer    **参数解释**:
    扫描总数。
    **取值范围**:
    不涉及。
  result.list.[N].task_id
    string    **参数解释**:
    任务id。
    **取值范围**:
    不涉及。
  result.list.[N].task_name
    string    **参数解释**:
    任务名。
    **取值范围**:
    不涉及。
  result.list.[N].scan_path
    string    **参数解释**:
    文件扫描路径。
    **取值范围**:
    不涉及。
  result.list.[N].file_name
    string    **参数解释**:
    文件名。
    **取值范围**:
    不涉及。
  result.list.[N].display_name
    string    **参数解释**:
    展示名称。
    **取值范围**:
    不涉及。
  result.list.[N].path
    string    **参数解释**:
    路径。
    **取值范围**:
    不涉及。
  result.list.[N].created_time
    string    **参数解释**:
    创建时间。
    **取值范围**:
    不涉及。
  result.list.[N].opensource.critical
    integer    **参数解释**:
    危急漏洞数。
    **取值范围**:
    不涉及。
  result.list.[N].opensource.high
    integer    **参数解释**:
    高危漏洞数。
    **取值范围**:
    不涉及。
  result.list.[N].opensource.medium
    integer    **参数解释**:
    中危漏洞数。
    **取值范围**:
    不涉及。
  result.list.[N].opensource.low
    integer    **参数解释**:
    低危漏洞数。
    **取值范围**:
    不涉及。
  result.list.[N].virus
    integer    **参数解释**:
    病毒文件数。
    **取值范围**:
    不涉及。
  result.list.[N].malware.high
    integer    **参数解释**:
    高危恶意代码文件数。
    **取值范围**:
    不涉及。
  result.list.[N].malware.medium
    integer    **参数解释**:
    中危恶意代码文件数。
    **取值范围**:
    不涉及。
  result.list.[N].malware.low
    integer    **参数解释**:
    低危恶意代码文件数。
    **取值范围**:
    不涉及。
  result.list.[N].status
    string    **参数解释**:
    状态。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "artifact": 0,
    "list": [
      {
        "created_time": "string",
        "display_name": "string",
        "file_name": "string",
        "malware": {
          "high": 0,
          "low": 0,
          "medium": 0
        },
        "opensource": {
          "critical": 0,
          "high": 0,
          "low": 0,
          "medium": 0
        },
        "path": "string",
        "scan_path": "string",
        "status": "string",
        "task_id": "string",
        "task_name": "string",
        "virus": 0
      }
    ],
    "malware": {
      "high": 0,
      "low": 0,
      "medium": 0
    },
    "opensource": {
      "critical": 0,
      "high": 0,
      "low": 0,
      "medium": 0
    },
    "task": 0,
    "total": 0,
    "virus": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

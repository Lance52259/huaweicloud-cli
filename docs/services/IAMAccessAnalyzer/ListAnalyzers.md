# ListAnalyzers

检索分析器的列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    单页最大结果数。
  --marker
    optional    string    query    页面标记。
  --type
    optional    string    query    分析器的类型。
    - account：账号级外部访问分析器
    - organization：组织级外部访问分析器
    - account_unused_access：账号级未使用访问分析器
    - organization_unused_access：组织级未使用访问分析器
    - account_privilege_escalation：账号级提权访问分析器
    - account_iam_best_practice：账号级IAM最佳实践分析器
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ListAnalyzers --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "analyzers": [
    {
      "created_at": "2023-09-07T07:26:23.440Z",
      "id": "{analyzer_id}",
      "last_analyzed_resource": "iam::{domain_id}:agency:{agency_name}",
      "last_resource_analyzed_at": "2023-09-07T07:26:23.440Z",
      "name": "my-analyzer",
      "status": "active",
      "tags": [
        {
          "key": "key-1",
          "value": "value-1"
        }
      ],
      "type": "account",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:analyzer:{analyzer_id}"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

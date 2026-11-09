# ListAnalyzers

检索分析器的列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  analyzers.[N].configuration.unused_access.unused_access_age
    integer    生成分析结果的预设天数。
  analyzers.[N].configuration.unused_access.unused_analysis_rule.exclusions.[N].account_ids.[N]
    array<string>    账号的唯一标识符（ID）。
  analyzers.[N].configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].key
    string    标签键。
  analyzers.[N].configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].value
    string    与标签键关联的字符串值。
  analyzers.[N].created_at
    string    分析器创建的时间。
  analyzers.[N].id
    string    分析器的唯一标识符。
  analyzers.[N].last_analyzed_resource
    string    最近分析的资源的唯一资源标识符。
  analyzers.[N].last_resource_analyzed_at
    string    最近一次分析资源的时间。
  analyzers.[N].last_all_analyzed_at
    string    最近一次分析全量资源的时间。
  analyzers.[N].name
    string    分析器的名称。
  analyzers.[N].organization_id
    string    组织ID。
  analyzers.[N].status
    string    分析器的状态。
    - active：激活
    - creating：创建中
    - disabled：禁用
    - failed：创建失败
  analyzers.[N].status_reason.code
    string    分析器当前状态的原因。
    - delegated_administrator_deregistered：委托管理员未注册
    - trusted_service_disabled：可信服务未开启
    - internal_error：内部错误
    - organization_deleted：组织已删除
    - service_linked_agency_creation_failed：服务关联委托创建失败
  analyzers.[N].status_reason.details
    string    分析器当前状态的详细原因。
  analyzers.[N].tags.[N].key
    string    标签键。
  analyzers.[N].tags.[N].value
    string    与标签键关联的字符串值。
  analyzers.[N].type
    string    分析器的类型。
    - account: 账号级外部访问分析器
    - organization：组织级外部访问分析器
    - account_unused_access：账号级未使用访问分析器
    - organization_unused_access：组织级未使用访问分析器
    - account_privilege_escalation：账号级提权访问分析器
    - account_iam_best_practice：账号级IAM最佳实践分析器
  analyzers.[N].urn
    string    分析器的唯一资源标识符。
  page_info.current_count
    integer    当前页中的项数。
  page_info.next_marker
    string    如果存在更多可用的输出，那么该值表示可用输出比当前响应中包含的更多。在后续调用此操作时，您可以在标记请求参数中使用此值，以获取输出的下一部分。您应该重复这个过程，直到next_marker返回为null。
```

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

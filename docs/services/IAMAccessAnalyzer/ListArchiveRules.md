# ListArchiveRules

检索为指定分析器创建的存档规则列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers/{{analyzer_id}}/archive-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --limit
    optional    integer    query    单页最大结果数。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ListArchiveRules --cli-profile=profileName --analyzer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  archive_rules.[N].created_at
    string    创建存档规则的时间。
  archive_rules.[N].filters.[N].criterion.contains.[N]
    array<string>    要匹配筛选器的“包含”运算符。
  archive_rules.[N].filters.[N].criterion.eq.[N]
    array<string>    要匹配筛选器的“等于”运算符。
  archive_rules.[N].filters.[N].criterion.exists
    boolean    要匹配筛选器的“存在”运算符。
  archive_rules.[N].filters.[N].criterion.neq.[N]
    array<string>    要匹配筛选器的“不等于”运算符。
  archive_rules.[N].filters.[N].key
    string    过滤键。
    - resource：资源URN
    - resource_type：资源类型
    - resource_owner_account：资源所有者账号
    - is_public：公共访问权限
    - id：分析结果ID
    - status：分析结果类型
    - principal_type：主体类型
    - principal_identifier：主体Identifier
    - change_type：分析结果状态的变化
    - existing_finding_id：已有分析结果ID
    - existing_finding_status：已有分析结果状态
    - condition.g:PrincipalUrn：主体URN
    - condition.g:PrincipalId：主体ID
    - condition.g:PrincipalAccount：主体账号
    - condition.g:PrincipalOrgId：主体OrgID
    - condition.g:PrincipalOrgPath：主体组织路径
    - condition.g:PrincipalOrgManagementAccountId：主体组织管理账号ID
    - condition.g:SourceIp：源IP
    - condition.g:SourceVpc：源VPC
    - condition.g:SourceVpce：源VPCE
    - finding_type：分析结果类型
  archive_rules.[N].id
    string    存档规则的唯一标识符。
  archive_rules.[N].name
    string    创建存档规则的名称。
  archive_rules.[N].updated_at
    string    上次更新存档规则的时间。
  archive_rules.[N].urn
    string    存档规则的唯一资源标识符。
  page_info.current_count
    integer    当前页中的项数。
  page_info.next_marker
    string    如果存在更多可用的输出，那么该值表示可用输出比当前响应中包含的更多。在后续调用此操作时，您可以在标记请求参数中使用此值，以获取输出的下一部分。您应该重复这个过程，直到next_marker返回为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "archive_rules": [
    {
      "created_at": "2023-09-07T08:35:41.997Z",
      "filters": [
        {
          "criterion": {
            "eq": [
              "iam:agency"
            ]
          },
          "key": "resource_type"
        }
      ],
      "id": "{archive_rule_id}",
      "name": "my-archive-rules",
      "updated_at": "2023-09-07T08:35:41.997Z",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:archiveRule:{analyzer_id}/{archive_rule_id}"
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

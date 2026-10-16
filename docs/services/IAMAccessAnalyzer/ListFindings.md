# ListFindings

检索指定分析器生成的访问分析结果列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers/{{analyzer_id}}/findings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --filters.[N].criterion.contains.[N]
    optional    array<string>    body    要匹配筛选器的“包含”运算符。
  --filters.[N].criterion.eq.[N]
    optional    array<string>    body    要匹配筛选器的“等于”运算符。
  --filters.[N].criterion.exists
    optional    boolean    body    要匹配筛选器的“存在”运算符。
  --filters.[N].criterion.neq.[N]
    optional    array<string>    body    要匹配筛选器的“不等于”运算符。
  --filters.[N].key
    optional    string    body    过滤键。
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
  --limit
    optional    integer    body    单页最大结果数。
  --marker
    optional    string    body    页面标记。
```

## 请求示例

1. 执行 `hcloud IAMAccessAnalyzer ListFindings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer ListFindings --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filters": [
      {
        "criterion": {
          "contains": [
            {}
          ],
          "eq": [
            {}
          ],
          "exists": true,
          "neq": [
            {}
          ]
        },
        "key": "value"
      }
    ],
    "limit": 1,
    "marker": "value"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer ListFindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "findings": [
    {
      "action": [
        "sts:agencies:assume"
      ],
      "analyzed_at": "2023-09-07T08:04:41.698Z",
      "condition": [
        {
          "key": "g:PrincipalOrgId",
          "value": "org_id"
        }
      ],
      "created_at": "2023-09-07T08:04:41.698Z",
      "id": "{finding_id}",
      "is_public": false,
      "principal": {
        "identifier": "{domain_id}",
        "type": "account"
      },
      "resource": "iam::{domain_id}:agency:{agency_name}",
      "resource_id": "{agency_id}",
      "resource_owner_account": "{domain_id}",
      "resource_type": "iam:agency",
      "status": "active",
      "updated_at": "2023-09-07T08:04:41.698Z"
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

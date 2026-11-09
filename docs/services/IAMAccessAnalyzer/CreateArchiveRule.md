# CreateArchiveRule

为指定的分析器创建存档规则。存档规则会自动存档符合您在创建规则时所定义条件的新结果。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers/{{analyzer_id}}/archive-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --filters.[N].key
    required    string    body    过滤键。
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
  --name
    required    string    body    创建存档规则的名称。
  --filters.[N].criterion.contains.[N]
    optional    array<string>    body    要匹配筛选器的“包含”运算符。
  --filters.[N].criterion.eq.[N]
    optional    array<string>    body    要匹配筛选器的“等于”运算符。
  --filters.[N].criterion.exists
    optional    boolean    body    要匹配筛选器的“存在”运算符。
  --filters.[N].criterion.neq.[N]
    optional    array<string>    body    要匹配筛选器的“不等于”运算符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAMAccessAnalyzer CreateArchiveRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer CreateArchiveRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
        "key": "resource"
      }
    ],
    "name": "string"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAMAccessAnalyzer CreateArchiveRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    存档规则的唯一标识符。
  urn
    string    存档规则的唯一资源标识符。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "{archive_rule_id}",
  "urn": "AccessAnalyzer:{region_id}:{domain_id}:archiveRule:{analyzer_id}/{archive_rule_id}"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

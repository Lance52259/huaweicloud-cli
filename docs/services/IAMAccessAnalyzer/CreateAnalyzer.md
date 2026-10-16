# CreateAnalyzer

为您的账号或者组织创建分析器。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    分析器的名称。
  --type
    required    string    body    分析器的类型。
    - account: 账号级外部访问分析器
    - organization：组织级外部访问分析器
    - account_unused_access：账号级未使用访问分析器
    - organization_unused_access：组织级未使用访问分析器
    - account_privilege_escalation：账号级提权访问分析器
    - account_iam_best_practice：账号级IAM最佳实践分析器
  --configuration.unused_access.unused_access_age
    optional    integer    body    生成分析结果的预设天数。
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].account_ids.[N]
    optional    array<string>    body    账号ID列表。
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].key
    optional    string    body    标签键。
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].value
    optional    string    body    与标签键关联的字符串值。
  --tags.[N].key
    optional    string    body    标签键。
  --tags.[N].value
    optional    string    body    与标签键关联的字符串值。
```

## 请求示例

1. 执行 `hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configuration": {
      "unused_access": {
        "unused_access_age": 1,
        "unused_analysis_rule": {
          "exclusions": [
            {
              "account_ids": [
                {}
              ],
              "resource_tags": [
                {
                  "key": "value",
                  "value": "value"
                }
              ]
            }
          ]
        }
      }
    },
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "type": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "{analyzer_id}",
  "urn": "AccessAnalyzer:{region_id}:{domain_id}:analyzer:{analyzer_id}"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

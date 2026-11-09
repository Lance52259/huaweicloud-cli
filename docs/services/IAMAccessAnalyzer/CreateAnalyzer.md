# CreateAnalyzer

为您的账号或者组织创建分析器。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    optional    array<string>    body    账号的唯一标识符（ID）。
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

1. **获取操作参数JSON骨架**

执行 `hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configuration": {
      "unused_access": {
        "unused_access_age": 0,
        "unused_analysis_rule": {
          "exclusions": [
            {
              "account_ids": [
                {}
              ],
              "resource_tags": [
                {
                  "key": "string",
                  "value": "string"
                }
              ]
            }
          ]
        }
      }
    },
    "name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "type": "account"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    分析器的唯一标识符。
  urn
    string    分析器的唯一资源标识符。
```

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

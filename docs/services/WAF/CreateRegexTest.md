# CreateRegexTest

拨测正则表达式有效性，校验正则语法及匹配效果（内部转发至引擎PII检测接口）

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/regex-test/test`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pattern
    required    string    body    待测试的正则表达式
  --text
    optional    string    body    待匹配的文本内容
```

## 请求示例

```bash
hcloud WAF CreateRegexTest --cli-profile=profileName --project_id=value --pattern=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    测试是否成功
  message
    string    测试结果消息
  matches.[N]
    array<string>    匹配结果列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "matches": [
    "string"
  ],
  "message": "string",
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

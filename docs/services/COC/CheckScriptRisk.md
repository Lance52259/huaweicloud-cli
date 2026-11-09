# CheckScriptRisk

根据作业内容，对作业评估风险，返回相关分析的结果和信息，结果仅供参考。
高危命令指影响系统或服务的正常运行，或造成系统特殊文件被恶意删除或修改命令。 高危命令检测通过校验规则正则匹配脚本内容中是否包含高危命令。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/job/analyze-job`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文。
  --x-project-id
    optional    string    header    项目ID。
  --x-user-profile
    optional    string    header    IAM5.0用户信息。
  --content
    required    string    body    脚本内容
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CheckScriptRisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CheckScriptRisk --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "echo aaa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CheckScriptRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.risk_level
    string    风险等级。
  data.blacklist_commands.[N].command_name
    string    命令。
  data.blacklist_commands.[N].command_rule
    string    匹配规则。
  data.blacklist_commands.[N].example
    string    实例。
  data.blacklist_commands.[N].description_en
    string    黑名单命令中文描述。
  data.blacklist_commands.[N].description_zh
    string    黑名单命令英文描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "blacklist_commands": [
      {
        "command_name": "rm command",
        "command_rule": "\\s*rm\\s+.*",
        "description_en": "The rm command is included, special system files may be maliciously deleted or modified.",
        "description_zh": "包含rm命令，可能造成系统特殊文件被恶意删除或修改。",
        "example": "rm test.txt "
      }
    ],
    "risk_level": "HIGH"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

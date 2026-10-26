# UpdateSecurityPolicyControl

批量更新实例的安全策略管控状态。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skills/security-policy-control`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --disabled_instances.[N]
    optional    array<string>    body    需要关闭安全策略管控的实例 ID 列表。
  --disabled_tags.[N]
    optional    array<string>    body    需要关闭安全策略管控的标签列表，格式为 key:value。
  --enabled_instances.[N]
    optional    array<string>    body    需要开启安全策略管控的实例 ID 列表。
  --enabled_tags.[N]
    optional    array<string>    body    需要开启安全策略管控的标签列表，格式为 key:value。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateSecurityPolicyControl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateSecurityPolicyControl --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "disabled_instances": [
      {}
    ],
    "disabled_tags": [
      {}
    ],
    "enabled_instances": [
      {}
    ],
    "enabled_tags": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateSecurityPolicyControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled_count
    integer    开启安全策略管控的资源数量。
  disabled_count
    integer    关闭安全策略管控的资源数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disabled_count": 1,
  "enabled_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

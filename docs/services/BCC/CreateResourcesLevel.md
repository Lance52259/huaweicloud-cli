# CreateResourcesLevel

新增资源分级

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/resource-levels`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID
  --providers.[N]
    required    array<string>    body    资源类型
  --resource_level
    required    integer    body    资源级别，创建时为5
  --resource_level_name
    required    string    body    资源分级名称，只能是汉字、大小写字母、下划线、中划线、数字组成，且不能以数字或者中划线或者下划线开头
  --apply_rule
    optional    string    body    应用的规则, 标签的格式为"[{\"key\": \"A\", "value\":\"a\"}]"
  --apply_type
    optional    integer    body    应用方式
  --compliance_rule_id
    optional    string    body    合规规则的id
  --description
    optional    string    body    描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC CreateResourcesLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC CreateResourcesLevel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apply_rule": "[{\"key\": \"A\", \"value\":\"a\"}]",
    "apply_type": 1,
    "compliance_rule_id": "682fe7f470a2df0dea9dbed9",
    "description": "test",
    "providers": [
      {}
    ],
    "resource_level": 2,
    "resource_level_name": "金融一般"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC CreateResourcesLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_level_id
    string    资源分级ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_level_id": "681b006230b4511a437d6fce"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

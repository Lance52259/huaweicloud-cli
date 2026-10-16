# CreateResourcesLevel

新增资源分级

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/resource-levels`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud BCC CreateResourcesLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC CreateResourcesLevel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apply_rule": "value",
    "apply_type": 1,
    "compliance_rule_id": "value",
    "description": "value",
    "providers": [
      {}
    ],
    "resource_level": 1,
    "resource_level_name": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud BCC CreateResourcesLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

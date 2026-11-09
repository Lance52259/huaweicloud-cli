# ModifyResourceLevel

修改资源分级，修改资源等级的应用类型、应用规则、合规规则id时，可能会导致某些资源的归属等级发生变动，或资源的合规结果发生更改

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/resource-levels/{{level_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账户ID
  --level_id
    required    string    path    资源等级ID
  --apply_rule
    optional    string    body    应用规则
  --apply_type
    optional    integer    body    应用方式
  --compliance_rule_id
    optional    string    body    合规规则的id
  --description
    optional    string    body    资源分级描述。
  --resource_level
    optional    integer    body    资源等级
  --resource_level_name
    optional    string    body    资源分级名称，只能是汉字、大小写字母、下划线、中划线、数字组成，且不能以数字或者中划线或者下划线开头
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC ModifyResourceLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ModifyResourceLevel --skeleton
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
    "resource_level": 0,
    "resource_level_name": "金融一般"
  },
  "path": {
    "domain_id": "value",
    "level_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC ModifyResourceLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

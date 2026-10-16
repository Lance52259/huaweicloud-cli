# ModifyResourceLevel

修改资源分级，修改资源等级的应用类型、应用规则、合规规则id时，可能会导致某些资源的归属等级发生变动，或资源的合规结果发生更改

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/resource-levels/{{level_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud BCC ModifyResourceLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ModifyResourceLevel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apply_rule": "value",
    "apply_type": 1,
    "compliance_rule_id": "value",
    "description": "value",
    "resource_level": 1,
    "resource_level_name": "value"
  },
  "path": {
    "domain_id": "value",
    "level_id": "value"
  }
}
```

```bash
hcloud BCC ModifyResourceLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

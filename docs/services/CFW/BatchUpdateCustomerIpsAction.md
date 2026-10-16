# BatchUpdateCustomerIpsAction

批量更新自定义IPS规则的动作

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ips/custom-rule/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    body    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --ips_ids.[N]
    required    array<string>    body    **参数解释**：
    ips规则ID， 可通过调用获取ips规则列表获取，通过data.records.ips_id获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --action_type
    optional    integer    body    **参数解释**：
    自定义IPS规则执行动作,仅更新自定义IPS规则场景下需要设置，其他场景无需设置
    **约束限制**：
      不涉及
    **取值范围**：
    0：只记录日志
    1：重置/拦截
    **默认取值**：
      不涉及
```

## 请求示例

1. 执行 `hcloud CFW BatchUpdateCustomerIpsAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchUpdateCustomerIpsAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_type": 1,
    "fw_instance_id": "value",
    "ips_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CFW BatchUpdateCustomerIpsAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    防火墙id
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "bc11e773-35cc-478c-a91c-772ed077e06e"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

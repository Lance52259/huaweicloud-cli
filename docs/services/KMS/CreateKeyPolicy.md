# CreateKeyPolicy

创建密钥策略

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/key-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyspace_id
    required    string    body    **参数解释：**
    密钥策略归属的可信密钥空间ID
    **约束限制：**
    满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --policy
    required    string    body    **参数解释：**
    密钥策略
    **约束限制：**
    转移后的JSON字符串
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --policy_name
    required    string    body    **参数解释：**
    策略策略名称
    **约束限制：**
    满足正则表达式^[a-zA-Z0-9:/_-]{1,255}$
    **取值范围：**
    1-255
    **默认取值：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    密钥策略描述信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud KMS CreateKeyPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateKeyPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "keyspace_id": "value",
    "policy": "value",
    "policy_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateKeyPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  policy_id
    string    **参数解释：**
    密钥策略ID
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "policy_id": "84e49084-d68a-413b-ad5b-d191209d0fc0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

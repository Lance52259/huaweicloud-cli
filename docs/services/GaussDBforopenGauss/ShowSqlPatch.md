# ShowSqlPatch

查询SQL PATCH信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sql-patch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --node_id
    required    string    query    **参数解释** :
    节点ID。
    **约束限制** :
    不涉及。
    **取值范围** :
    由 32 个字符（英文字母、数字、-或\），后跟 "no"，再跟 "14" 或 "20" 组成的字符串。
    **默认取值** :
    不涉及。
  --sql_id
    required    string    query    **参数解释** :
    慢SQL的ID。
    **约束限制** :
    不涉及。
    **取值范围** :
    由数字组成，且长度为1~256个字符。
    **默认取值** :
    不涉及。
  --database_name
    optional    string    query    **参数解释** :
    数据库名称。慢SQL场景可以不填，其他场景必填。
    **约束限制** :
    不能使用模板库，且是已存在的数据库名称。
    模板库包括 template0 ，template1。
    **取值范围** :
    只能由字母、数字、_及$组成，且长度为0~63个字符，不能以数字开头。
    **默认取值** :
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ShowSqlPatch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowSqlPatch --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "node_id": "value",
    "sql_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowSqlPatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  patch_name
    string    **参数解释**:
    PATCH名称。
    **取值范围**:
    不涉及。
  hint
    string    **参数解释**:
    PATCH内容（Hint文本）。对于abort 类型的SQL PATCH此字段为空。
    **取值范围**:
    不涉及。
  patch_status
    string    **参数解释**:
    PATCH状态。
    **取值范围**:
    - enabled：表示SQL PATCH生效。
    - disabled：表示SQL PATCH失效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hint": "indexscan(t1)",
  "patch_name": "patch1",
  "patch_status": "enabled/disabled"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

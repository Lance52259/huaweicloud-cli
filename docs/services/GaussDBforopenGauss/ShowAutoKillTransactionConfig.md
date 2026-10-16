# ShowAutoKillTransactionConfig

获取实例自动中止事务配置。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/transactions/get-auto-kill-config`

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
  --type
    required    string    query    **参数解释**:
    自动查杀配置类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - exec_time：代表长事务。
    - xlog_quantity：代表大事务。
    
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowAutoKillTransactionConfig --cli-profile=profileName --project_id=value --instance_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    **参数解释**:
    配置类型。
    **取值范围**:
    不涉及。
  usernames.[N]
    array<string>    **参数解释**:
    筛选用户名。
  threshold
    integer    **参数解释**:
    阈值。
    **取值范围**:
    不涉及。
  auto_stop
    boolean    **参数解释**:
    配置是否开启。
    **取值范围**:
    不涉及。
  database_names.[N]
    array<string>    **参数解释**:
    当前实例包含的所有数据库。
  database_names_select.[N]
    array<string>    **参数解释**:
    筛选数据库名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_stop": false,
  "database_names": [
    "postgres"
  ],
  "database_names_select": [
    "postgres"
  ],
  "threshold": 86400,
  "type": "exec_time",
  "usernames": [
    "root"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

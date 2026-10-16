# CreateDdmUser

账号用于连接和管理逻辑库。一个DDM账号可以关联多个逻辑库。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --base_authority.[N]
    required    array<string>    body    **参数解释**：
    
    DDM实例账号的基础权限。
    
    **约束限制**：
    
    无
    
    **取值范围**：
    
    CREATE、DROP、ALTER、INDEX、INSERT、DELETE、UPDATE、SELECT的任意集合
    
    **默认取值**：
    
    不涉及。
  --name
    required    string    body    **参数解释**：
    
    实例账号名称。
    
    **约束限制**：
    
    - 长度为1-32个字符。
    - 必须以字母开头。
    - 可以包含字母、数字、下划线，不能包含其它特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
      不涉及。
  --password
    required    string    body    **参数解释**：
    
    实例账号密码。
    
    **约束限制**：
    
    - 长度为8~32个字符。
    - 至少包含三种字符组合：小写字母、大写字母、数字、特殊字符 ~ ! @ # % ^ * - _ + ?
    - 不能使用简单、强度不够、容易被猜测的密码。
    - 不能与账号名称或者倒序的账号名称相同。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --databases.[N].name
    optional    string    body    **参数解释**：
    
    已创建的逻辑库名称。 表示给账号授予逻辑库权限。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --description
    optional    string    body    **参数解释**：
    
    实例账号的描述信息。
    
    **约束限制**：
    
    - 长度不超过256个字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --password_lifetime
    optional    integer    body    **参数解释**：
    
    DDM实例账号的密码有效期。
    
    **约束限制**：
    
    不涉及。
    
    
    **取值范围**：
    
    取值范围为0-65535的整数，单位为天。
    
    0与空表示密码永不过期。
    
    **默认取值**：
    
    默认值为空，永不过期。
```

## 请求示例

1. 执行 `hcloud DDM CreateDdmUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateDdmUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "base_authority": [
      {}
    ],
    "databases": [
      {
        "name": "value"
      }
    ],
    "description": "value",
    "name": "value",
    "password": "value",
    "password_lifetime": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateDdmUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

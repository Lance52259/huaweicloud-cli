# ListDdmUsers

查询账号列表。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/users`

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
  --limit
    optional    integer    query    **参数解释**：
    
    分页参数: 每页记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于0且小于等于128。
    
    **默认取值**：
    
    默认值是10。
  --offset
    optional    integer    query    **参数解释**：
    
    分页参数: 起始值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于等于0。
    
    **默认取值**：
    
    默认值是0。
```

## 请求示例

```bash
hcloud DDM ListDdmUsers --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].name
    string    **参数解释**：
    
    DDM实例账号的名称。
    
    **取值范围**：
    
    不涉及。
  users.[N].status
    string    **参数解释**：
    
    DDM实例账号的状态。
    
    **取值范围**：
    
    不涉及。
  users.[N].base_authority.[N]
    array<string>    **参数解释**：
    
    DDM实例账号的基础权限。
    
    **取值范围**：
    
    取值为：CREATE、DROP、ALTER、INDEX、INSERT、DELETE、UPDATE、SELECT
  users.[N].password_lifetime
    integer    **参数解释**：
    
    DDM实例账号密码的有效期。
    
    **取值范围**：
    
    取值范围为0-65535的整数，单位为天。
    
    0与空表示密码永不过期。
  users.[N].password_last_changed
    string    **参数解释**：
    
    DDM实例账号密码最近一次的修改时间。
    
    格式为yyyy-mm-ddThh:mm:ssZ。其中，T指定某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    
    **取值范围**：
    
    不涉及。
  users.[N].description
    string    **参数解释**：
    
    账号的描述信息。
    
    **取值范围**：
    
    不涉及。
  users.[N].created
    string    **参数解释**：
    
    DDM实例账号的创建时间。
    
    格式为yyyy-mm-ddThh:mm:ssZ。其中，T指定某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    
    **取值范围**：
    
    不涉及。
  users.[N].databases.[N].name
    string    **参数解释**：
    
    关联的逻辑库名称。
    
    **取值范围**：
    
    不涉及。
  users.[N].expiration_time
    string    **参数解释**：
    
    DDM实例账号的创建时间。
    
    格式为yyyy-mm-ddThh:mm:ssZ。其中，T指定某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    
    **取值范围**：
    
    不涉及。
  offset
    integer    **参数解释**：
    
    分页参数: 起始值。
    
    **取值范围**：
    
     大于等于0。
  limit
    integer    **参数解释**：
    
    分页参数: 每页记录数。
    
    **取值范围**：
    
    大于0且小于等于128。
  total
    integer    **参数解释**：
    
    总记录数。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 1,
  "offset": 0,
  "total": 3,
  "users": [
    {
      "base_authority": [
        "SELECT"
      ],
      "created": "2025-12-12T04:03:46+0000",
      "databases": [
        {
          "name": "logicdb1"
        }
      ],
      "description": "for project a",
      "name": "testuser",
      "password_last_changed": "2025-12-12T04:03:46+0000",
      "password_lifetime": null,
      "status": "RUNNING"
    }
  ]
}
```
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

# ListTargetsOfPolicyGroup

查询指定策略组所应用的对象。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/policy-groups/{{policy_group_id}}/target`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_group_id
    required    string    path    策略组id。
  --target_type
    optional    string    query    应用对象的类型：
    - USER：表示用户。
    - USERGROUP：表示用户组。
    - APPGROUP：应用组。
    - OU：组织单元。
    - ALl：所有类型
```

## 请求示例

```bash
hcloud WorkspaceApp ListTargetsOfPolicyGroup --cli-profile=profileName --project_id=value --policy_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  targets.[N].target_id
    string    对象ID。
  targets.[N].target_name
    string    对象名称。
  targets.[N].target_type
    string    对象类型。
    - USER：表示用户。
      target_id：为用户ID。
      target_name：为用户name。
    - USERGROUP：表示用户组。
      target_id：为用户组ID。
      target_name：为用户组name。
    - APPGROUP：应用组。
      target_id：应用组id。
      target_name：应用组名称。
    - OU：组织单元。
      target_id：OUID。
      target_name：OU名称。
    - ALL：表示所有。
      target_id：default-apply-all-targets。
      target_name：All-Targets。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "targets": [
    {
      "target_id": "S-1-5-21-1065092785-1316984780-3147557180-9999",
      "target_name": "All-Targets-123",
      "target_type": "USER"
    },
    {
      "target_id": "192.168.1.1",
      "target_name": "192.168.1.1",
      "target_type": "CLIENTIP"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ExecuteDatabaseOmUserAction

进行数据库运维账户操作。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/om-user/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --operation
    required    string    body    **参数解释**：
    操作类型。
    **取值范围**：
    addOmUser：添加运维用户。
    deleteOmUser：删除运维用户。
    increaseOmUserPeriod：延长用户有效期。
```

## 请求示例

```bash
hcloud DWS ExecuteDatabaseOmUserAction --cli-profile=profileName --project_id=value --cluster_id=value --operation=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    integer    **参数解释**：
    错误码。非0皆为异常场景。
    **取值范围**：
    不涉及。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
  om_user_info.om_user_status
    string    **参数解释**：
    运维账户状态。
    **取值范围**：
    on、off
  om_user_info.om_user_expires_time
    integer    **参数解释**：
    运维账户过期状态。格式是有效的时间戳。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": 0,
  "error_msg": null,
  "om_user_info": {
    "om_user_expires_time": 1747214333491,
    "om_user_status": "on"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

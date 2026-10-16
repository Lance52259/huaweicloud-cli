# ListHotspotSessionConfig

查询热点会话迁移配置。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/hotspot-session-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询的数量，值区间[1-100]。
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

```bash
hcloud WorkspaceApp ListHotspotSessionConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    string    唯一标识。
  items.[N].project_id
    string    项目id。
  items.[N].hotspot_session_migration_enable
    boolean    是否开启热点会话迁移。取值为：
    false：表示关闭。
    true：表示开启。
  items.[N].hotspot_exit_session_num
    integer    热点时退出会话个数。
  items.[N].non_migrate_users.[N].user_id
    string    用户id。
  items.[N].non_migrate_users.[N].user_name
    string    用户名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "hotspot_exit_session_num": 4,
      "hotspot_session_migration_enable": true,
      "id": "895110260098859008",
      "non_migrate_users": [
        {
          "user_id": "da16f9b8bc9444029cc171a4f7286353",
          "user_name": "test"
        }
      ],
      "project_id": "601xxxx57dfa4e90xxxxxx11c18c8"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

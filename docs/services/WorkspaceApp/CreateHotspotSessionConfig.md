# CreateHotspotSessionConfig

创建热点会话迁移配置。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/hotspot-session-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --hotspot_exit_session_num
    required    integer    body    热点时退出会话个数。
  --hotspot_session_migration_enable
    required    boolean    body    是否开启热点会话迁移。取值为：
    false：表示关闭。
    true：表示开启。
  --non_migrate_users.[N].user_id
    optional    string    body    用户id。
  --non_migrate_users.[N].user_name
    optional    string    body    用户名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp CreateHotspotSessionConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateHotspotSessionConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "hotspot_exit_session_num": 1,
    "hotspot_session_migration_enable": false,
    "non_migrate_users": [
      {
        "user_id": "xxx-xxx",
        "user_name": "user001"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp CreateHotspotSessionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    唯一标识。
  hotspot_session_migration_enable
    boolean    是否开启热点会话迁移。取值为：
    false：表示关闭。
    true：表示开启。
  hotspot_exit_session_num
    integer    热点时退出会话个数。
  non_migrate_users.[N].user_id
    string    用户id。
  non_migrate_users.[N].user_name
    string    用户名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hotspot_exit_session_num": 2,
  "hotspot_session_migration_enable": true,
  "non_migrate_users": [
    {
      "user_id": "da16f9b8btest029cc171a4f7286353",
      "user_name": "test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

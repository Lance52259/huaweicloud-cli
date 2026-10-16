# CreateRemoteAssistance

创建远程协助。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/{{desktop_id}}/remote-assistance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
```

## 请求示例

```bash
hcloud Workspace CreateRemoteAssistance --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  share_space_id
    string    协同空间ID。
  status
    string    协同空间状态
    - OPEN 协同空间已创建
    - CLOSE 协同空间已关闭
    - WAIT_USER_CONFIRM 等待用户确认进入远程协助
    - WAIT_USER_ACCESS 等待用户进入远程协助
  desktop_id
    string    桌面的desktopId。
  initiator_type
    string    发起方类型
    - ADMIN_INITIATE 管理员发起
    - ENDUSER_INITIATE 终端用户发起
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktop_id": "a130ab3a-72bf-4b71-baa9-af4987c8e338",
  "initiator_type": "ADMIN_INITIATE",
  "share_space_id": "abvccch3jk12h3kj123hkj12",
  "status": "OPEN"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

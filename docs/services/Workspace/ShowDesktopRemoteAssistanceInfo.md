# ShowDesktopRemoteAssistanceInfo

根据桌面id查询远程协助信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/{{desktop_id}}/remote-assistance`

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
hcloud Workspace ShowDesktopRemoteAssistanceInfo --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  share_space_id
    string    协同空间ID。
  invitation_code
    string    协同空间邀请码(大写英文+数字,共8位)。
  share_space_name
    string    协同空间名称。
  share_space_passwd
    string    协同空间密码。
  private_share_link
    string    专线分享链接。
  internet_share_link
    string    互联网分享链接。
  create_time
    string    创建时间 UTC时间，格式为：yyyy-MM-dd'T'HH:mm:ss'Z。'
  status
    string    协同空间状态
    - OPEN 协同空间已创建
    - CLOSE 协同空间已关闭
    - WAIT_USER_CONFIRM 等待用户确认进入远程协助
    - WAIT_USER_ACCESS 等待用户进入远程协助
  failed_reason
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-03-28T00:00:00Z",
  "internet_share_link": "https://127.0.0.1:9445/#/share-space?username=xxx\u0026workspace_id=xxx\u0026code=D1F32GF6",
  "invitation_code": "D1F32AA6",
  "private_share_link": "https://127.0.0.1:9445/#/share-space?username=xxx\u0026workspace_id=xxx\u0026code=D1F32GF6",
  "share_space_id": "abvccch3jk12h3kj123hkj12",
  "share_space_name": "testShareSpaceName",
  "status": "OPEN"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

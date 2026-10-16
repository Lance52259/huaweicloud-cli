# ListDesktopsConnectStatus

查询桌面连接状态列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/connect-desktops`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connect_status
    optional    string    query    桌面的连接状态。
    
    - UNREGISTER：表示桌面未注册时的状态（桌面启动后，会自动注册）。关机后也会出现未注册的状态。
    - REGISTERED：表示桌面注册以后，等待用户连接的状态。
    - CONNECTED：表示用户已经成功连接，正在使用桌面。
    - DISCONNECTED：表示桌面与客户端断开会话后显示的状态，可能为关闭客户端窗口，或客户端与桌面网络断开引起。
  --limit
    optional    integer    query    查询结果中想要返回的信息条目数量,用于分页查询，取值范围0-2000，默认值100。
  --offset
    optional    integer    query    从查询结果中的第几条数据开始返回,用于分页查询，取值范围0-2000，默认从0开始。
  --user_names
    optional    array<string>    query    桌面所属用户，批量筛选，最多不超过100个用户。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopsConnectStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopsConnectStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connect_status": "value",
    "limit": 1,
    "offset": 1,
    "user_names": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktopsConnectStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktops.[N].desktop_id
    string    桌面id。
  desktops.[N].desktop_name
    string    桌面名称。
  desktops.[N].connect_status
    string    桌面的连接状态。
    
    - UNREGISTER：表示桌面未注册时的状态（桌面启动后，会自动注册）。关机后也会出现未注册的状态。
    - REGISTERED：表示桌面注册以后，等待用户连接的状态。
    - CONNECTED：表示用户已经成功连接，正在使用桌面。
    - DISCONNECTED：表示桌面与客户端断开会话后显示的状态，可能为关闭客户端窗口，或客户端与桌面网络断开引起。
  desktops.[N].attach_users.[N].id
    string    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  desktops.[N].attach_users.[N].name
    string    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
  desktops.[N].attach_users.[N].user_group
    string    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  desktops.[N].attach_users.[N].type
    string    对象类型，可选值为：
    - USER：用户。
    - GROUP：用户组。
  total_count
    integer    桌面总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktops": [
    {
      "attach_users": [
        {
          "id": "string",
          "name": "string",
          "type": "USER",
          "user_group": "string"
        }
      ],
      "connect_status": "string",
      "desktop_id": "string",
      "desktop_name": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

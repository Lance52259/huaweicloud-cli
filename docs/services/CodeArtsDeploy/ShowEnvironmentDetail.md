# ShowEnvironmentDetail

查询环境详情。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/applications/{{application_id}}/environments/{{environment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --environment_id
    required    string    path    环境id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ShowEnvironmentDetail --cli-profile=profileName --application_id=value --environment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result.id
    string    环境id
  result.name
    string    环境名称
  result.description
    string    环境描述
  result.os
    string    操作系统
  result.project_id
    string    项目ID
  result.nick_name
    string    用户昵称
  result.deploy_type
    integer    部署类型：0表示主机, 1表示kubernetes
  result.created_time
    string    创建时间
  result.instance_count
    integer    环境下主机实例数量
  result.created_by.user_id
    string    用户id
  result.created_by.user_name
    string    用户名
  result.permission.can_delete
    boolean    是否有删除环境权限
  result.permission.can_deploy
    boolean    是否有部署权限
  result.permission.can_edit
    boolean    是否有编辑环境权限
  result.permission.can_manage
    boolean    是否有编辑环境权限矩阵的权限
  result.permission.can_view
    boolean    是否有环境的查看权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "created_by": {
      "user_id": "6baa7454109d47c192f22078fe6cda20",
      "user_name": "devcloud_devcloud_l00490255_01"
    },
    "created_time": "2023-06-20T16:53:29Z",
    "deploy_type": 0,
    "description": "",
    "id": "a0a2274acc4f482bb2ecf49f865879fa",
    "name": "casdasd",
    "nick_name": "AB边账号",
    "os": "linux",
    "permission": {
      "can_delete": true,
      "can_deploy": true,
      "can_edit": true,
      "can_manage": true,
      "can_view": true
    }
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

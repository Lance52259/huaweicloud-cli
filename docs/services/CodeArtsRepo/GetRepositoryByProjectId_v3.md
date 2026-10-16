# GetRepositoryByProjectId

不建议再使用,建议使用/{repository_uuid}/status

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_uuid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_uuid
    required    string    path    仓库的uuid,用来指定需要查看的仓库
```

## 请求示例

```bash
hcloud CodeArtsRepo GetRepositoryByProjectId/v3 --cli-profile=profileName --repository_uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.createAt
    string    创建时间
  result.groupName
    string    仓库组名(克隆地址中域名后面仓库名前的一段 示例：git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git  组名：Demo00228)
  result.httpUrl
    string    https url
  result.id
    string    仓库uuid(由CreateRepository接口返回)
  result.name
    string    仓库名
  result.projectId
    string    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  result.projectIsDelete
    string    项目是否被删除
  result.repoId
    string    仓库主键id
  result.sshUrl
    string    ssh url
  result.visibilityLevel
    integer    是否可见：0私有仓库，20公有仓库
  result.webUrl
    string    web url 访问路径
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "createAt": "2019-10-21 17:49:33",
    "groupName": "Demo00228",
    "httpUrl": "https://repo.alpha.devcloud.inhuawei.com/Demo00228/testword.git",
    "id": "dadb20863d7d4ef8bc0b4740db7358be",
    "name": "testword",
    "projectId": "4838955a48e2492bbe44b31bc4c272f6",
    "projectIsDelete": "false",
    "repoId": "472210",
    "sshUrl": "git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git",
    "visibilityLevel": 0,
    "webUrl": "https://alpha.devcloud.inhuawei.com/repo/472210/home"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

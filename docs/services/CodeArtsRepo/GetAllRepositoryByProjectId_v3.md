# GetAllRepositoryByProjectId

获取仓库列表 模糊查询支持范围,如果未传入project_id，则支持按仓库名或项目名模糊查询，否则，只按仓库名模糊匹配。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/projects/{{project_uuid}}/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_uuid
    required    string    path    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  --page_index
    optional    integer    query    分页索引，从1开始计数
  --page_size
    optional    integer    query    每页条目数
  --search
    optional    string    query    搜索关键字
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo GetAllRepositoryByProjectId/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo GetAllRepositoryByProjectId/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_uuid": "value"
  },
  "query": {
    "page_index": 1,
    "page_size": 1,
    "search": "value"
  }
}
```

```bash
hcloud CodeArtsRepo GetAllRepositoryByProjectId/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.repositorys.[N].createAt
    string    创建时间
  result.repositorys.[N].groupName
    string    仓库组名(克隆地址中域名后面仓库名前的一段 示例：git@repo.alpha.devcloud.inhuawei.com:Demo00228/testword.git  组名：Demo00228)
  result.repositorys.[N].httpUrl
    string    https url
  result.repositorys.[N].id
    string    仓库uuid(由CreateRepository接口返回)
  result.repositorys.[N].name
    string    仓库名
  result.repositorys.[N].projectId
    string    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  result.repositorys.[N].projectIsDelete
    string    项目是否被删除
  result.repositorys.[N].repoId
    string    仓库主键id
  result.repositorys.[N].sshUrl
    string    ssh url
  result.repositorys.[N].visibilityLevel
    integer    是否可见：0私有仓库，20公有仓库
  result.repositorys.[N].webUrl
    string    web url 访问路径
  result.total
    integer    仓库总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "repositorys": [
      {
        "createAt": "2019-10-15 09:40:26",
        "groupName": "Demo00228",
        "httpUrl": "https://repo.alpha.devcloud.inhuawei.com/Demo00228/CreatRepository_2qD5i.git",
        "id": "d0457f74cc5b43d989ded7248f71b4e5",
        "name": "CreatRepository_2qD5i",
        "projectId": "4838955a48e2492bbe44b31bc4c272f6",
        "projectIsDelete": "false",
        "repoId": "468480",
        "sshUrl": "git@repo.alpha.devcloud.inhuawei.com:Demo00228/CreatRepository_2qD5i.git",
        "visibilityLevel": 0,
        "webUrl": "https://alpha.devcloud.inhuawei.com/repo/468480/home"
      }
    ],
    "status": "success",
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

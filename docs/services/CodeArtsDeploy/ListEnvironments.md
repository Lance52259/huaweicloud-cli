# ListEnvironments

查询应用下环境列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/applications/{{application_id}}/environments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --project_id
    required    string    query    项目id
  --name
    optional    string    query    要查询的环境名称
  --page_index
    optional    integer    query    分页页码， 表示从此页开始查询， page大于等于1
  --page_size
    optional    integer    query    每页显示的条目数量，size小于等于100
  --sort_dir
    optional    string    query    排序顺序，DESC降序，ASC升序
  --sort_key
    optional    string    query    排序字段，支持按照环境名称|用户名称|创建时间|用户昵称排序
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy ListEnvironments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListEnvironments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "name": "value",
    "page_index": 1,
    "page_size": 1,
    "project_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy ListEnvironments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  total
    integer    应用下环境总数
  result.[N].id
    string    环境id
  result.[N].name
    string    环境名称
  result.[N].description
    string    环境描述
  result.[N].os
    string    操作系统
  result.[N].project_id
    string    项目ID
  result.[N].nick_name
    string    用户昵称
  result.[N].deploy_type
    integer    部署类型：0表示主机, 1表示kubernetes
  result.[N].created_time
    string    创建时间
  result.[N].instance_count
    integer    环境下主机实例数量
  result.[N].created_by.user_id
    string    用户id
  result.[N].created_by.user_name
    string    用户名
  result.[N].permission.can_delete
    boolean    是否有删除环境权限
  result.[N].permission.can_deploy
    boolean    是否有部署权限
  result.[N].permission.can_edit
    boolean    是否有编辑环境权限
  result.[N].permission.can_manage
    boolean    是否有编辑环境权限矩阵的权限
  result.[N].permission.can_view
    boolean    是否有环境的查看权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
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
    }
  ],
  "status": "success",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowTaskListByProjectId

根据DEVCLOUD_PROJECT_UUID查询该项目下的任务列表。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的数量,每页最多显示100条
  --offset
    optional    integer    query    分页索引，偏移量
```

## 请求示例

```bash
hcloud CodeArtsCheck ShowTaskListByProjectId --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].task_id
    string    任务id
  tasks.[N].task_name
    string    任务名字
  tasks.[N].creator_id
    string    创建者id
  tasks.[N].git_url
    string    代码仓地址
  tasks.[N].git_branch
    string    代码仓分支,如果是MR模式，为源分支
  tasks.[N].created_at
    string    创建时间
  tasks.[N].last_check_time
    string    上一次检查时间
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "created_at": "2020-02-20 11:21:11",
      "creator_id": "ecadebb5041***9780f3d905e20",
      "git_branch": "master",
      "git_url": "git@codehub.dev****_02201119.git",
      "last_check_time": "2020-02-20 11:37:46",
      "task_id": "435b58e********d01c94a6",
      "task_name": "CSharp_02201119"
    },
    {
      "created_at": "2020-02-20 11:21:11",
      "creator_id": "ecadebb3664*****",
      "git_branch": "master",
      "git_url": "git@codehub.dev****_02201119.git",
      "last_check_time": "2020-02-20 11:37:46",
      "task_id": "435b58343tg5g36907c1384d01c94a6",
      "task_name": "CSharp_066"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

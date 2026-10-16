# CreateTask

新建检查任务但是不执行。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --git_branch
    required    string    body    仓库分支
  --git_url
    required    string    body    仓库地址
  --language.[N]
    required    array<string>    body    检查语言，数组格式，支持cpp,java,js,python,php,css,html,go,typescript,csharp
  --access_token
    optional    string    body    仓库有权限的用户token
  --check_type.[N]
    optional    array<string>    body    检查类型，数组格式，默认为source
  --enable_fossbot
    optional    boolean    body    是否打开fossbot检查,默认不开
  --endpoint_id
    optional    string    body    仓库有权限的用户endpointId
  --inc_config.action
    optional    string    body    webhook事件状态，open/close/update
  --inc_config.event_type
    optional    string    body    webhook触发事件类型,merge_request/push_request
  --inc_config.git_source_branch
    optional    string    body    增量检查代码源分支
  --inc_config.git_target_branch
    optional    string    body    增量检查代码目标分支
  --inc_config.merge_id
    optional    string    body    MR唯一标示ID
  --inc_config.parent_task_id
    optional    string    body    需要关联的父任务ID，流水线创建或MR创建任务需要该参数
  --inc_config.title
    optional    string    body    MR标题
  --resource_pool_id
    optional    string    body    资源池id，可以从资源池管理页面获取
  --rule_sets.[N].language
    optional    string    body    检查语言，支持cpp,java,js,python,php,css,html,go,typescript
  --rule_sets.[N].ruleset_id
    optional    string    body    规则集id，需要从web界面获取
  --task_type
    optional    string    body    检查类型，支持full/inc两种类型，full表示全量检查，inc表示mr检查
  --username
    optional    string    body    仓库有权限的用户名
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck CreateTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_token": "value",
    "check_type": [
      {}
    ],
    "enable_fossbot": true,
    "endpoint_id": "value",
    "git_branch": "value",
    "git_url": "value",
    "inc_config": {
      "action": "value",
      "event_type": "value",
      "git_source_branch": "value",
      "git_target_branch": "value",
      "merge_id": "value",
      "parent_task_id": "value",
      "title": "value"
    },
    "language": [
      {}
    ],
    "resource_pool_id": "value",
    "rule_sets": [
      {
        "language": "value",
        "ruleset_id": "value"
      }
    ],
    "task_type": "value",
    "username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsCheck CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    检查任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "d161fd0**********cb3c1d6a783e"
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

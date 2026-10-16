# ListProjectJobs

查询项目任务列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{project_id}}/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --page_index
    required    integer    query    **参数解释**：
    分页页码， 表示从此页开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用数字，大于等于0。
  --page_size
    required    integer    query    **参数解释**：
    每页显示的条目数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用数字，小于等于100。
  --build_status
    optional    string    query    构建状态过滤条件
  --by_group
    optional    boolean    query    是否分组
  --creator_id
    optional    string    query    创建人ID
  --group_path_id
    optional    string    query    分组ID
  --search
    optional    string    query    查询条件
  --sort_field
    optional    string    query    排序的字段
  --sort_order
    optional    string    query    排序顺序
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ListProjectJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ListProjectJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "build_status": "value",
    "by_group": true,
    "creator_id": "value",
    "group_path_id": "value",
    "page_index": 1,
    "page_size": 1,
    "search": "value",
    "sort_field": "value",
    "sort_order": "value"
  }
}
```

```bash
hcloud CodeArtsBuild ListProjectJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    任务ID
  jobs.[N].job_name
    string    任务名称
  jobs.[N].job_creator
    string    任务创建者
  jobs.[N].user_name
    string    用户名称
  jobs.[N].last_build_time
    number    最新执行时间
  jobs.[N].health_score
    integer    健康分值
  jobs.[N].source_code
    string    代码来源
  jobs.[N].last_build_status
    string    最新构建状态
  jobs.[N].is_finished
    boolean    是否已结束
  jobs.[N].disabled
    boolean    是否已禁用
  jobs.[N].favorite
    boolean    是否已收藏
  jobs.[N].is_modify
    boolean    是否有修改任务权限
  jobs.[N].is_delete
    boolean    是否有删除任务权限
  jobs.[N].is_execute
    boolean    是否有执行任务权限
  jobs.[N].is_copy
    boolean    是否有复制任务权限
  jobs.[N].is_forbidden
    boolean    是否有禁用任务权限
  jobs.[N].is_view
    boolean    是否有查看任务权限
  jobs.[N].last_build_user
    string    最后一次构建用户
  jobs.[N].trigger_type
    string    触发类型
  jobs.[N].build_time
    integer    构建时间
  jobs.[N].scm_web_url
    string    代码仓web地址
  jobs.[N].scm_type
    string    代码仓类型
  jobs.[N].repo_id
    string    代码仓ID
  jobs.[N].build_project_id
    string    构建项目ID
  jobs.[N].last_job_running_status
    string    最后一次构建时间
  jobs.[N].last_build_user_id
    string    最后一次构建用户ID
  total
    integer    任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "disabled": true,
      "favorite": true,
      "health_score": 75,
      "id": "2a86c3c1ed18416399279fe6........",
      "is_copy": true,
      "is_delete": true,
      "is_execute": true,
      "is_finished": true,
      "is_forbidden": true,
      "is_modify": true,
      "is_view": true,
      "job_creator": "ae22fd035f354cfa8d82a3f1........",
      "job_name": "demo",
      "last_build_status": "blue",
      "last_build_time": 1608004535000,
      "source_code": "test",
      "user_name": "test"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

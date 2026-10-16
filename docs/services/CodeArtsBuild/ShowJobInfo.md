# ShowJobInfo

查看构建任务构建信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{job_id}}/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowJobInfo --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.id
    string    构建任务ID
  result.project_id
    string    构建工程ID,唯一对应codeci_job_id
  result.project_permission_switch
    boolean    使用项目权限
  result.build_time
    string    执行时间
  result.charge_time
    string    收费时间
  result.create_time
    integer    任务创建时间
  result.disabled
    boolean    是否已禁用
  result.favorite
    boolean    是否已收藏
  result.source_code
    string    代码来源
  result.running_status
    string    运行状态
  result.new_build
    boolean    重新运行
  result.job_name
    string    任务名称
  result.is_copy
    boolean    是否有复制任务权限
  result.is_delete
    boolean    是否有删除任务权限
  result.is_execute
    boolean    是否有执行任务权限
  result.is_forbidden
    boolean    是否有禁用任务权限
  result.is_manager
    boolean    是否有管理任务权限
  result.is_modify
    boolean    是否有修改任务权限
  result.is_view
    boolean    是否有查看任务权限
  result.last_build_status
    string    最终构建状态
  result.last_build_time
    integer    最后构建时间
  result.health_score
    integer    健康度
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": "error_message",
  "result": {
    "build_time": 27.51,
    "charge_time": 15.17,
    "create_time": 1717574458000,
    "disabled": false,
    "favorite": false,
    "health_score": 74,
    "id": "f5af662119404ad187437cd272b5099b",
    "is_copy": true,
    "is_delete": true,
    "is_execute": true,
    "is_forbidden": true,
    "is_manager": true,
    "is_modify": false,
    "is_view": true,
    "job_name": "jobname",
    "last_build_status": "success",
    "last_build_time": 1721793407000,
    "new_build": false,
    "project_id": "85caf40575794f989920-5216d1148af6",
    "project_permission_switch": false,
    "running_status": "Finished",
    "source_code": "test"
  },
  "status": "success"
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

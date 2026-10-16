# ShowTask

查询导入导出任务详情

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/ies/task/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --id
    required    string    path    任务id
```

## 请求示例

```bash
hcloud MetaStudio ShowTask --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource
    string    资源
  task_name
    string    任务名称
  begin_time
    string    任务开始时间
  end_time
    string    任务结束时间
  task_type
    string    任务类型
  operator
    string    操作人
  total_count
    integer    导入总数
  success_count
    integer    成功数
  failure_count
    integer    失败数
  task_status
    string    任务状态
  task_id
    string    任务ID
  user_id
    string    操作用户ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": 1744276967708,
  "end_time": 1744276967708,
  "failure_count": 1,
  "operator": "adminUserAccount",
  "resource": "knowledge-intent-question-create",
  "success_count": 2,
  "task_id": "fd1c56acbb2c4b1aa24ba37df99f3129",
  "task_name": "导入问答对",
  "task_status": 0,
  "task_type": 0,
  "total_count": 3,
  "user_id": "246748d3d76b4779aea38c201a284810"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

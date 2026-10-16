# ListSecretTask

查询任务列表。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/csms/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的个数。 默认值：50。
  --marker
    optional    string    query    分页查询起始的任务ID，为空时为查询第一页。
  --secret_name
    optional    string    query    凭据的名称。
  --status
    optional    string    query    任务状态。取值 ： 
    - SUCCESS ：任务轮转成功。
    - FAILED ：任务轮转失败。
  --task_id
    optional    string    query    任务ID。
    该参数与其他参数不能同时存在。
```

## 请求示例

1. 执行 `hcloud CSMS ListSecretTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS ListSecretTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "secret_name": "value",
    "status": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud CSMS ListSecretTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    任务数量
  tasks.[N].task_id
    string    任务ID
  tasks.[N].secret_name
    string    凭据名称。
  tasks.[N].rotation_func_urn
    string    FunctionGraph函数的urn。
  tasks.[N].task_status
    string    任务状态。
  tasks.[N].operate_type
    string    轮转类型。
  tasks.[N].task_time
    integer    任务创建时间。
  tasks.[N].attempt_nums
    integer    轮转尝试次数。
  tasks.[N].task_error_code
    string    任务错误码。
  tasks.[N].task_error_msg
    string    任务错误信息。
  next_marker
    string    下一页查询地址（本页的末尾任务ID）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "next_marker": "xxxxxx",
  "tasks": [
    {
      "attempt_nums": 3,
      "operate_type": "MULTI_USER",
      "rotation_func_urn": "urn:fss:cn-north-4:xxxxxxxx:function:default:xxxx:xxxxx",
      "secret_name": "xxxx",
      "task_id": "xxxx",
      "task_status": "SUCCESS",
      "task_time": 1715436899000
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

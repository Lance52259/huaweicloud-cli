# ListTask

查询任务列表

- 云服务：OptVerse（OptVerse）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/optverse/{{service_type}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_type
    required    string    path    服务类型，针对不同服务，为用户提前填充对应值，用户侧不需单独赋值；二维切割-方形件固定为 regular-plate，二维切割-异形件固定为 irregular-textile， 数学规划求解器固定为 optverse-mpsolver
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为300，取值范围[1,300]
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]
```

## 请求示例

```bash
hcloud OptVerse ListTask/v2 --cli-profile=profileName --project_id=value --service_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    任务数量
  tasks.[N].task_id
    string    任务ID
  tasks.[N].status
    string    任务状态
  tasks.[N].start_time
    string    开始时间
  tasks.[N].end_time
    string    结束时间
  tasks.[N].create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "tasks": [
    {
      "create_time": "2024-05-16T08:40:00.453Z",
      "end_time": null,
      "start_time": "2024-05-16T08:40:00.663Z",
      "status": "Running",
      "task_id": "032b3df0-adcd-4a39-a4e6-f0ec9707fcc8"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

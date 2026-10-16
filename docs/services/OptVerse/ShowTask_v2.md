# ShowTask

获取任务详情

- 云服务：OptVerse（OptVerse）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/optverse/{{service_type}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_type
    required    string    path    服务类型，针对不同服务，为用户提前填充对应值，用户侧不需单独赋值；二维切割-方形件固定为 regular-plate，二维切割-异形件固定为 irregular-textile， 数学规划求解器固定为 optverse-mpsolver
  --task_id
    required    string    path    任务id
  --input_enable
    optional    boolean    query    是否返回输入信息，默认为false； 当前暂不支持该功能，后续扩展
```

## 请求示例

```bash
hcloud OptVerse ShowTask/v2 --cli-profile=profileName --project_id=value --service_type=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
  input_json
    object    用户输入
  status
    string    状态
  progress
    object    任务进度
  output_json
    object    输出
  start_time
    string    开始时间
  end_time
    string    结束时间
  create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2019-08-24T14:15:22Z",
  "end_time": "2019-08-24T14:15:22Z",
  "input_json": {},
  "output_json": {},
  "progress": {},
  "start_time": "2019-08-24T14:15:22Z",
  "status": "Succeeded",
  "task_id": "string"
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

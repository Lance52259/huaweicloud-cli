# ShowBuildRecordFlowGraph

获取构建记录的有向无环图

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/record/{{build_flow_record_id}}/flow-graph`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_flow_record_id
    required    string    path    父任务构建记录ID
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowBuildRecordFlowGraph --cli-profile=profileName --build_flow_record_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result.edges.[N].from
    string    依赖子任务ID
  result.edges.[N].to
    string    被依赖的子任务ID
  result.vertices.[N].id
    string    子任务构建记录ID
  result.vertices.[N].status
    string    子任务执行状态
  result.vertices.[N].display_name
    string    子任务名称
  result.vertices.[N].build_duration
    integer    子任务构建耗时
  result.vertices.[N].start_time
    string    子任务开始时间
  result.vertices.[N].finish_time
    string    子任务结束时间
  result.vertices.[N].build_no
    string    子任务构建编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "edges": [
      {
        "from": "d5587caf-05d7-42af-8ed2-daa20eb1de1b",
        "to": "af81a8ff-1d53-4e0a-9108-fa7880366e73"
      }
    ],
    "vertices": [
      {
        "build_duration": 38156,
        "build_no": "535",
        "display_name": "job4",
        "finish_time": "2020-12-30T17:33:27+08:00",
        "id": "7607d919-6c21-43b3-a06e-ee016ff8e7c7",
        "start_time": "2020-12-30T17:33:11+08:00",
        "status": "SUCCESS"
      }
    ]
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

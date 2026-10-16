# UpdateTaskArchivedStatus

任务的归档和取消归档操作，归档成功之后的任务不会在任务列表显示。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/kmp-control/tasks/archive`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --archived
    required    boolean    query    是否归档。
    -  false：否 
     - true：是
  --id
    required    string    body    任务或者工作空间ID。
```

## 请求示例

```bash
hcloud KooMap UpdateTaskArchivedStatus --cli-profile=profileName --archived=true --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
true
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

该云服务暂无内置错误码数据。

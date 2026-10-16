# DeleteHarvestTask

删除Live2VOD任务。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/ott/harvest/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --job_id
    required    string    query    任务ID
```

## 请求示例

```bash
hcloud Live DeleteHarvestTask/v1 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "OttHarvestJob_1716336706_1716340306_0acdsds"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "The resource to access is not exists",
  "job_id": "OttHarvestJob_1716336706_1716340306_0acdsds"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

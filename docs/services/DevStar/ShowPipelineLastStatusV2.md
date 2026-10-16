# ShowPipelineLastStatusV2

查询应用流水线最近一次运行状态查询接口

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v2/pipelines/{{pipeline_id}}/status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --pipeline_id
    required    string    path    流水线ID
```

## 请求示例

```bash
hcloud DevStar ShowPipelineLastStatusV2 --cli-profile=profileName --pipeline_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pipeline_id
    string    流水线id
  name
    string    流水线名称
  status
    string    执行状态
  result
    string    执行结果
  executor
    string    执行人
  start_time
    string    启动时间
  finish_time
    string    结束时间
  detail_url
    string    运行详情链接
  modify_url
    string    编辑链接
  build_id
    string    流水线执行序号
  stages.[N].display_name
    string    阶段名称
  stages.[N].status
    string    阶段状态
  stages.[N].result
    string    阶段执行结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build_id": 3,
  "detail_url": "https://alpha.devcloud.inhuawei.com/pipeline/project/745530bde08d405c9dfc409ecfd331bd/pipeline/detail/ffa5be0cf22f4435a39109c34cafa37f",
  "executor": "devstar_user",
  "finish_time": "2020-06-12 09:30:56.0",
  "modify_url": "https://alpha.devcloud.inhuawei.com/pipeline/project/745530bde08d405c9dfc409ecfd331bd/pipeline/modify/ffa5be0cf22f4435a39109c34cafa37f",
  "name": "20200520",
  "pipeline_id": "ffa5be0cf22f4435a39109c34cafa37f",
  "stages": [
    {
      "display_name": "源代码",
      "result": "success",
      "status": "completed"
    }
  ],
  "start_time": "2020-06-12 09:28:32.0",
  "status": "completed"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "pipeline_id : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

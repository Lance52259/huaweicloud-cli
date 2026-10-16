# ShowJobDetail

查询任务的详情。

通过任务ID可以查看任务的状态
当任务结束时返回应用代码存放的位置。

- 接口鉴权方式
通过华为云服务获取的用户token。

- 代码生成位置
应用代码生成后的地址，目前支持codehub地址和压缩包下载地址。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/jobs/{{job_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型，缺省值为“zh-cn”。
    
    枚举值：
    - zh-cn：中文
    - en-us：英文
  --job_id
    required    string    path    任务 ID: 可以通过调用 RunDevstarTemplateJob 返回结果获取
```

## 请求示例

```bash
hcloud DevStar ShowJobDetail --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务的id。
  name
    string    任务的名称。
  job_status
    object    任务的状态。
  job_result
    string    任务结果信息。
  show_type
    string    任务显示类型，页面显示使用字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "zNvQCYTy",
  "job_result": "running",
  "job_status": {
    "initPipeline": {
      "createTime": 1587896259000,
      "elapsedTime": 2,
      "endTime": 1587896275897,
      "name": "创建流水线",
      "startTime": 1587896260331,
      "status": "running"
    },
    "initRepository": {
      "context": {
        "web_url": "生成代码仓的地址"
      },
      "createTime": 1587896259000,
      "elapsedTime": "15",
      "endTime": 1587896275897,
      "name": "生成代码",
      "startTime": 1587896260331,
      "status": "success"
    }
  },
  "name": "zNvQCYTy"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "权限错误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "权限错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

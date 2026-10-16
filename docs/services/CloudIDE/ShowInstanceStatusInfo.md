# ShowInstanceStatusInfo

查询某个IDE实例的状态

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/instances/{{instance_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    CodeArtsIDEOnline实例id
```

## 请求示例

```bash
hcloud CloudIDE ShowInstanceStatusInfo --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.server_url
    string    服务链接
  result.status
    string    实例状态。
    - DELETED 已删除
    - DELETE_FAILED 删除失败
    - DELETING 删除中
    - READY 热实例就绪状态
    - RUNNING 正在运行
    - STARTING 正在启动
    - STOPPED 已停止
    - STOPPING 停止中
    - UPDATE 更新Schdule信息
    - WAITING 热实例创建初始态
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "server_url": "xxxx",
    "status": "STARTING"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# UpdateInstanceActivity

刷新IDE实例活跃状态，超过该实例设置的过期时间后实例自动关闭。

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`PUT /v2/instances/{{instance_id}}/activity`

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
hcloud CloudIDE UpdateInstanceActivity --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.expiration
    integer    过期时间。UNIX时间戳，单位毫秒。eg:1635905480465
  result.instance_id
    string    CodeArtsIDEOnline实例id
  result.interval
    integer    CodeArtsIDEOnline实例自动休眠时长，单位‘分钟’
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "expiration": 1635837203706,
    "instance_id": "zhkfjt",
    "interval": 30
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IDE.00010129",
  "error_msg": "Instance does not belong to the user or tenant"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IDE.00010030",
  "error_msg": "instance not exist"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "IDE.00010048",
  "error_msg": "active error:instance status error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

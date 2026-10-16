# UpgradeInstanceMinorVersion

升级实例小版本。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/minor-version/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --engine_minor_version
    optional    string    body    引擎目标小版本号，设置为latest时，即升级到最新版本。
  --proxy_minor_version
    optional    string    body    Proxy代理节点目标版本号，设置为latest时，即升级到最新版本。
```

## 请求示例

```bash
hcloud DCS UpgradeInstanceMinorVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    后台任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "ff8080818fccb9d1018fd5961a797777"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4062",
  "error_msg": "Invalid instance_id parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

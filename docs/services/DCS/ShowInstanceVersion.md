# ShowInstanceVersion

获取对应实例内核版本号。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ShowInstanceVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  engine_minor_version
    string    当前实例内核小版本信息。
  latest_engine_minor_version
    string    DCS实例最新的内核小版本信息。
  proxy_minor_version
    string    当前实例proxy代理节点版本信息。
  latest_proxy_minor_version
    string    DCS实例最新的proxy代理节点版本信息。
  engine_minor_version_upgradable
    boolean    当前实例内核是否可以升级。
  proxy_minor_version_upgradable
    boolean    当前实例proxy代理节点是否可以升级。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "engine_minor_version": "6.0.1.0",
  "engine_minor_version_upgradable": false,
  "latest_engine_minor_version": "6.0.1.0",
  "latest_proxy_minor_version": "5.0.14.0",
  "proxy_minor_version": "5.0.14.0",
  "proxy_minor_version_upgradable": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

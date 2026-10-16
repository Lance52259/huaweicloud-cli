# ListLifeCycleTypeConfigurations

根据type查询Apollo配置项life.cycle.type.action，获取对应的配置信息。不传type时返回所有配置项。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/scheduled-tasks/life-cycle-type/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    string    query    触发场景类型。POST_CREATE_DESKTOP_SUCCESS：创建桌面成功后，POST_REBUILD_DESKTOP_SUCCESS：重建桌面成功后，POST_REATTACH_DESKTOP_SUCCESS：触发重建的分配用户任务成功后，POST_DESKTOP_DISCONNECTED：桌面断开连接后，POST_DESKTOP_CANNOT_CONNECT：桌面无法连接。不传时返回所有配置项。
```

## 请求示例

```bash
hcloud Workspace ListLifeCycleTypeConfigurations --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}.min_wait_time
    integer    最小等待时长，单位分钟。
  {*}.default_wait_time
    integer    默认等待时长，单位分钟。
  {*}.min_exec_time
    integer    最小执行周期，单位分钟。
  {*}.default_exec_time
    integer    默认执行周期，单位分钟。
  {*}.support_exec_time
    boolean    是否支持执行周期。
  {*}.actions.[N].action
    string    动作名称。STOP：关机，HIBERNATE：休眠，REBOOT：重启，EXECUTE_SCRIPT：执行脚本。
  {*}.actions.[N].min_wait_time
    integer    最小等待时长，单位分钟。如果不填，则使用父级的 min_wait_time。
  {*}.actions.[N].default_wait_time
    integer    默认等待时长，单位分钟。如果不填，则使用父级的 default_wait_time。
  {*}.actions.[N].min_exec_time
    integer    最小执行周期，单位分钟。如果不填，则使用父级的 min_exec_time。
  {*}.actions.[N].default_exec_time
    integer    默认执行周期，单位分钟。如果不填，则使用父级的 default_exec_time。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "POST_CREATE_DESKTOP_SUCCESS": {
    "actions": [
      {
        "action": "STOP"
      },
      {
        "action": "HIBERNATE"
      },
      {
        "action": "REBOOT"
      },
      {
        "action": "EXECUTE_SCRIPT"
      }
    ],
    "default_exec_time": 0,
    "default_wait_time": 0,
    "min_exec_time": 0,
    "min_wait_time": 0
  },
  "POST_DESKTOP_CANNOT_CONNECT": {
    "actions": [
      {
        "action": "STOP"
      },
      {
        "action": "HIBERNATE"
      },
      {
        "action": "REBOOT",
        "default_exec_time": 1440,
        "default_wait_time": 10,
        "min_exec_time": 60,
        "min_wait_time": 3
      },
      {
        "action": "EXECUTE_SCRIPT"
      }
    ],
    "default_exec_time": 1440,
    "default_wait_time": 10,
    "min_exec_time": 0,
    "min_wait_time": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

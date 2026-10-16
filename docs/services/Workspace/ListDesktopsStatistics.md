# ListDesktopsStatistics

统计租户下的普通桌面、桌面池状态，默认仅统计总数。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_pool_ids
    optional    array<string>    query    待查询的桌面池ID列表
  --desktop_type
    optional    array<string>    query    桌面类型，为空时查所有桌面。
    - DEDICATED：普通桌面，包括专享桌面、专属桌面等
    - POOLED：池桌面，即桌面池里的桌面
  --statistics_type
    optional    array<string>    query    统计类型，为空时仅统计桌面总数 |- - attach-state 按照分配状态统计 - login-state 按照登录状态统计 - run-state 按照运行状态统计。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopsStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopsStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_pool_ids": [
      "value1"
    ],
    "desktop_type": [
      "value1"
    ],
    "statistics_type": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktopsStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    桌面总数。
  attach_statistics.attached_num
    integer    已分配个数。
  attach_statistics.unattached_num
    integer    未分配个数。
  attach_statistics.attaching_num
    integer    分配中个数。
  attach_statistics.attach_error_num
    integer    分配失败的个数。
  run_state_statistics.stop_num
    integer    已关机个数。
  run_state_statistics.active_num
    integer    运行中个数。
  run_state_statistics.error_num
    integer    故障个数。
  run_state_statistics.hibernated_num
    integer    已休眠个数。
  login_state_statistics.in_use_num
    integer    使用中个数。
  login_state_statistics.unregistered_num
    integer    未注册个数。
  login_state_statistics.unable_to_connect_num
    integer    无法连接个数。
  login_state_statistics.ready_num
    integer    就绪个数。
  login_state_statistics.disconnected_num
    integer    断开连接个数。
  desktop_pool_statistics.[N].desktop_pool_id
    string    桌面池id。
  desktop_pool_statistics.[N].desktop_pool_name
    string    桌面池名称。
  desktop_pool_statistics.[N].total_num
    integer    桌面总数。
  desktop_pool_statistics.[N].attach_statistics.attached_num
    integer    已分配个数。
  desktop_pool_statistics.[N].attach_statistics.unattached_num
    integer    未分配个数。
  desktop_pool_statistics.[N].attach_statistics.attaching_num
    integer    分配中个数。
  desktop_pool_statistics.[N].attach_statistics.attach_error_num
    integer    分配失败的个数。
  desktop_pool_statistics.[N].run_state_statistics.stop_num
    integer    已关机个数。
  desktop_pool_statistics.[N].run_state_statistics.active_num
    integer    运行中个数。
  desktop_pool_statistics.[N].run_state_statistics.error_num
    integer    故障个数。
  desktop_pool_statistics.[N].run_state_statistics.hibernated_num
    integer    已休眠个数。
  desktop_pool_statistics.[N].login_state_statistics.in_use_num
    integer    使用中个数。
  desktop_pool_statistics.[N].login_state_statistics.unregistered_num
    integer    未注册个数。
  desktop_pool_statistics.[N].login_state_statistics.unable_to_connect_num
    integer    无法连接个数。
  desktop_pool_statistics.[N].login_state_statistics.ready_num
    integer    就绪个数。
  desktop_pool_statistics.[N].login_state_statistics.disconnected_num
    integer    断开连接个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

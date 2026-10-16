# ListFactoryTaskOverview

此接口可以查询实例运行状态，包括当天、昨天、前天以及近7天的实例状态情况。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/monitor/task-statistics-overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID
  --is_own
    optional    string    query    是否查询当前用户的实例，默认为false，表示查询全部用户实例，为true时，表示查询当前用户的实例。
  --query_days
    optional    string    query    查询的天数，取值范围为：today、yesterday、before_yesterday、all，默认为today，表示查询今天的数据，支持查询近7天的数据。
    today：查询当天的实例状态数量，
    yesterday：查询昨天的实例状态数量，
    before_yesterday：查询前天的实例状态数量，
    all：查询7天前到当天的实例状态总量。
```

## 请求示例

```bash
hcloud DataArtsStudio ListFactoryTaskOverview --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fail_count
    integer    失败的实例数量
  force_success_count
    integer    强制成功的实例数量
  freeze_count
    integer    冻结的实例数量
  ignore_success_count
    integer    忽略失败的实例数量
  manual_stop_count
    integer    取消的实例数量
  pause_count
    integer    暂时的实例数量
  running_count
    integer    运行中的实例数量
  running_exception_count
    integer    异常的实例数量
  skip_count
    integer    跳过的实例数量
  success_count
    integer    运行成功的实例数量
  total_count
    integer    实例总数
  waiting_confirm_count
    integer    待确认执行的实例数量
  waiting_count
    integer    等待运行的实例数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fail_count": 0,
  "force_success_count": 0,
  "freeze_count": 0,
  "ignore_success_count": 0,
  "manual_stop_count": 6,
  "pause_count": 0,
  "running_count": 0,
  "running_exception_count": 0,
  "skip_count": 0,
  "success_count": 15,
  "total_count": 21,
  "waiting_confirm_count": 0,
  "waiting_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.20990",
  "error_msg": "Cannot perform the operation because the release package has been released."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowScheduledTasks

查询定时任务详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/scheduled-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud Workspace ShowScheduledTasks --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务id。
  task_type
    string    任务类型。START：开机，STOP：关机，REBOOT：重启，HIBERNATE：休眠，REBUILD：重建系统盘，EXECUTE_SCRIPT：执行脚本。scheduled_type为LIFE_CYCLE时，不支持START、REBUILD。
  task_name
    string    任务名称。
  force_execute
    boolean    是否强制执行。
  scheduled_type
    string    执行周期类型。FIXED_TIME：指定时间，DAY：按天，WEEK：按周，MONTH：按月，LIFE_CYCLE：指定场景下触发。
  life_cycle_type
    string    触发场景类型。仅当scheduled_type为LIFE_CYCLE时，生效。POST_CREATE_DESKTOP_SUCCESS：创建桌面成功后，POST_REBUILD_DESKTOP_SUCCESS：重建桌面成功后，POST_REATTACH_DESKTOP_SUCCESS：触发重建的分配用户任务成功后。
  life_cycle_exec_period
    integer    触发式任务执行周期，单位分钟。最小1分钟，最大10080分钟（7天），默认1440分钟（1天）。
  day_interval
    integer    周期按天时：按x天间隔执行。
  week_list
    string    周期按周时：取值1~7，分别对应周日~周六，英文逗号分隔，如1,2,7。
  month_list
    string    周期按月时：取值1~12，英文逗号分隔，如1,3,12。
  date_list
    string    周期按月时：取值1~31及L(代表当月最后一天)，英文逗号分隔，如1,2,28,L。
  scheduled_date
    string    周期指定时间时：表示指定的日期，格式为yyyy-MM-dd。
  scheduled_time
    string    指定的执行时间点，格式为HH:mm:ss。
  expire_time
    string    到期时间，格式为yyyy-MM-dd HH:mm:ss。
  description
    string    描述。
  extra_params
    string    扩展参数，json格式。
  apply_objects.[N].object_id
    string    对象ID。
  apply_objects.[N].object_type
    string    对象类型，可选值为：
    - DESKTOP：桌面。
    - DESKTOP_POOL：桌面池。
    - ALL_DESKTOPS: 所有桌面。
    - DESKTOP_TAG：桌面标签。
  apply_objects.[N].object_name
    string    对象名称。
  gray_count
    integer    灰度对象数量，优先级高于gray_desktop_ids。
  gray_desktop_ids.[N]
    array<string>    灰度执行的桌面id列表，优先级低于gray_count。
  gray_fail_threshold
    integer    灰度失败阈值，灰度执行失败次数达到该值时，不执行下一批任务。
  time_zone
    string    时区。
  wait_time
    integer    触发式任务触发后，等待时长。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apply_objects": [
    {
      "object_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "object_name": "测试桌面",
      "object_type": "DESKTOP"
    }
  ],
  "date_list": "1,2,28,L",
  "day_interval": 1,
  "description": "一个描述。",
  "expire_time": "2022-12-31 09:00:00",
  "extra_params": "{ \"notify_message\": \"测试\" }",
  "force_execute": true,
  "gray_count": 0,
  "gray_desktop_ids": [
    "string"
  ],
  "gray_fail_threshold": 0,
  "id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
  "life_cycle_type": "string",
  "month_list": "1,3,12",
  "scheduled_date": "2022-12-23",
  "scheduled_time": "09:00:00",
  "scheduled_type": "FIXED_TIME",
  "task_name": "测试任务",
  "task_type": "START",
  "time_zone": "GMT+8",
  "wait_time": 0,
  "week_list": "1,2,7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

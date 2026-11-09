# UpdateScheduledTasks

修改定时任务。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/scheduled-tasks/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID。
  --apply_object_update_type
    optional    string    body    应用对象更新类型，FULL_COVERAGE：全量覆盖；CLEAR_ALL：清空所有。
  --apply_objects.[N].object_id
    optional    string    body    对象ID。
  --apply_objects.[N].object_name
    optional    string    body    对象名称。
  --apply_objects.[N].object_type
    optional    string    body    对象类型，可选值为：
    - DESKTOP：桌面。
    - DESKTOP_POOL：桌面池。
    - ALL_DESKTOPS: 所有桌面。
    - DESKTOP_TAG：桌面标签。
  --date_list
    optional    string    body    周期按月时：取值1~31及L(代表当月最后一天)，英文逗号分隔，如1,2,28,L。
  --day_interval
    optional    integer    body    周期按天时：按x天间隔执行。
  --description
    optional    string    body    描述。
  --enable
    optional    boolean    body    是否启用。
  --expire_time
    optional    string    body    到期时间，格式为yyyy-MM-dd HH:mm:ss。
  --extra_params
    optional    string    body    扩展参数，json格式。
  --force_execute
    optional    boolean    body    是否强制执行。
  --gray_count
    optional    integer    body    灰度对象数量，优先级高于gray_desktop_ids。只支持脚本执行。
  --gray_desktop_ids.[N]
    optional    array<string>    body    灰度执行的桌面id列表，优先级低于gray_count。只支持脚本执行。
  --gray_fail_threshold
    optional    integer    body    灰度失败阈值，灰度执行失败次数达到该值时，不执行下一批任务。只支持脚本执行。
  --is_gray
    optional    boolean    body    任务是否灰度执行，供远程脚本使用。
  --life_cycle_exec_period
    optional    integer    body    触发式任务执行周期，单位分钟。最小1分钟，最大10080分钟（7天）。
  --life_cycle_type
    optional    string    body    触发场景。POST_CREATE_DESKTOP_SUCCESS：创建桌面成功后，POST_REBUILD_DESKTOP_SUCCESS：重建桌面成功后，POST_REATTACH_DESKTOP_SUCCESS：触发重建的分配用户任务成功后，POST_DESKTOP_DISCONNECTED：桌面断开连接后。
  --month_list
    optional    string    body    周期按月时：取值1~12，英文逗号分隔，如1,3,12。
  --priority
    optional    integer    body    优先级。触发式任务使用。
  --scheduled_date
    optional    string    body    周期指定时间时：表示指定的日期，格式为yyyy-MM-dd。
  --scheduled_time
    optional    string    body    指定的执行时间点，格式为HH:mm:ss。
  --scheduled_type
    optional    string    body    执行周期类型，可选值为：
    - FIXED_TIME：指定时间。
    - DAY：按天。
    - WEEK：按周。
    - MONTH：按月。
    - LIFE_CYCLE：指定场景下触发。
  --task_name
    optional    string    body    任务名称。
  --time_zone
    optional    string    body    时区。
  --wait_time
    optional    integer    body    触发式任务触发后，等待时长。
  --week_list
    optional    string    body    周期按周时：取值1~7，分别对应周日~周六，英文逗号分隔，如1,2,7。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateScheduledTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateScheduledTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apply_object_update_type": "CLEAR_ALL",
    "apply_objects": [
      {
        "object_id": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
        "object_name": "测试桌面",
        "object_type": "DESKTOP"
      }
    ],
    "date_list": "1,2,28,L",
    "day_interval": 1,
    "description": "一个描述",
    "enable": true,
    "expire_time": "2022-12-31 09:00:00",
    "extra_params": "{ \"notify_message\": \"测试\" }",
    "force_execute": false,
    "gray_count": 0,
    "gray_desktop_ids": [
      {}
    ],
    "gray_fail_threshold": 0,
    "is_gray": true,
    "life_cycle_exec_period": 1440,
    "life_cycle_type": "string",
    "month_list": "1,3,12",
    "priority": 0,
    "scheduled_date": "2022-12-23",
    "scheduled_time": "09:00:00",
    "scheduled_type": "FIXED_TIME",
    "task_name": "测试任务",
    "time_zone": "Asia/Shanghai",
    "wait_time": 0,
    "week_list": "1,2,7"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

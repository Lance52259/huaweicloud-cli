# UpdateUpgradeTask

修改升级任务配置。
- 仅传入的字段会被更新，未传入的字段保持不变

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/upgrade-task/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --apply_objects.[N].object_id
    optional    string    body    对象ID（object_type为ALL_DESKTOPS、ALL_USERS或ALL_IMAGES时可为null）
  --apply_objects.[N].object_type
    optional    string    body    应用对象类型，包括DESKTOP（单桌面）、ALL_DESKTOPS（全部桌面）、DESKTOP_POOL（桌面池）、DESKTOP_TAG（桌面标签）、ALL_USERS（全部用户）、USER（单个用户）、USER_GROUP（用户组）、ALL_IMAGES（全部镜像）、APPLICATION_SERVER（应用服务器）、APPLICATION_SERVER_GROUP（应用服务器组）
  --date_list
    optional    string    body    周期按月时：取值1~31及L(代表当月最后一天)
  --day_interval
    optional    integer    body    按天跳过天数
  --description
    optional    string    body    任务描述
  --execute_strategy
    optional    integer    body    执行策略：0-全量下发 1-灰度下发
  --expire_enable
    optional    integer    body    过期时间开启：0-未开启 1-开启
  --expire_time
    optional    string    body    过期时间
  --extra_params
    optional    string    body    扩展参数（JSON格式）
  --gray_fail_threshold
    optional    integer    body    首批执行失败阈值
  --gray_object_ids
    optional    string    body    灰度对象id列表（JSON数组格式）
  --grayscale_rule
    optional    integer    body    灰度规则：0-确定 1-随机（execute_strategy=1时使用）
  --is_enable
    optional    integer    body    启用状态：0-未启用 1-启用
  --is_force_execute
    optional    integer    body    是否强制升级：0-否 1-是
  --is_notify
    optional    integer    body    是否通知：0-不通知 1-通知
  --min_version
    optional    string    body    低于此版本升级
  --month_list
    optional    string    body    周期按月时：取值1~12，英文逗号分隔
  --random_first_batch_count
    optional    integer    body    随机首批执行数
  --scheduled_date
    optional    string    body    周期指定时间时：表示指定的日期
  --scheduled_end_time
    optional    string    body    时间窗结束时间
  --scheduled_time
    optional    string    body    指定的执行时间点
  --scheduled_type
    optional    string    body    执行周期类型：FIXED_TIME-指定时间 DAY-按天 WEEK-按周 MONTH-按月
  --target_version
    optional    string    body    升级目标版本
  --task_name
    optional    string    body    任务名称
  --timezone
    optional    string    body    时区
  --week_list
    optional    string    body    周期按周时：取值1~7，英文逗号分隔，如1,2,7
```

## 请求示例

1. 执行 `hcloud Workspace UpdateUpgradeTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateUpgradeTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "value",
        "object_type": "value"
      }
    ],
    "date_list": "value",
    "day_interval": 1,
    "description": "value",
    "execute_strategy": 1,
    "expire_enable": 1,
    "expire_time": "value",
    "extra_params": "value",
    "gray_fail_threshold": 1,
    "gray_object_ids": "value",
    "grayscale_rule": 1,
    "is_enable": 1,
    "is_force_execute": 1,
    "is_notify": 1,
    "min_version": "value",
    "month_list": "value",
    "random_first_batch_count": 1,
    "scheduled_date": "value",
    "scheduled_end_time": "value",
    "scheduled_time": "value",
    "scheduled_type": "value",
    "target_version": "value",
    "task_name": "value",
    "timezone": "value",
    "week_list": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateUpgradeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

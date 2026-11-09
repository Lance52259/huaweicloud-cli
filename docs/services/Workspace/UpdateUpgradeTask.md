# UpdateUpgradeTask

修改升级任务配置。
- 仅传入的字段会被更新，未传入的字段保持不变

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/upgrade-task/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateUpgradeTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateUpgradeTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "string",
        "object_type": "DESKTOP"
      }
    ],
    "date_list": "string",
    "day_interval": 0,
    "description": "string",
    "execute_strategy": 0,
    "expire_enable": 0,
    "expire_time": "string",
    "extra_params": "string",
    "gray_fail_threshold": 0,
    "gray_object_ids": "string",
    "grayscale_rule": 0,
    "is_enable": 0,
    "is_force_execute": 0,
    "is_notify": 0,
    "min_version": "string",
    "month_list": "string",
    "random_first_batch_count": 0,
    "scheduled_date": "string",
    "scheduled_end_time": "string",
    "scheduled_time": "string",
    "scheduled_type": "FIXED_TIME",
    "target_version": "string",
    "task_name": "string",
    "timezone": "string",
    "week_list": "string"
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
hcloud Workspace UpdateUpgradeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

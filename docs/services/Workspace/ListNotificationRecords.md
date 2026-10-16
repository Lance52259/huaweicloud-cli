# ListNotificationRecords

查询通知拦截记录

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/users/notification-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --query_type
    required    string    query    通过该类型查询桌面或桌面池相关的通知拦截记录
    - DESKTOP: 查找当前projectId下与桌面相关的通知拦截记录
    - DESKTOP_POOL: 查找当前projectId下与桌面池相关的通知拦截记录
  --desktop_name
    optional    string    query    桌面名
  --desktop_pool_name
    optional    string    query    桌面池名称，桌面池名称必须保证唯一。桌面名称只允许输入中文、大写字母、小写字母、数字、中划线，长度范围为1~255。
  --limit
    optional    integer    query    用于分页查询，取值范围0-1000，默认值1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - operate_time 发送时间
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --type
    optional    string    query    过滤出与SMN通知类型一致的通知拦截记录
    - EMAIL: 通过邮件查找通知拦截记录
    - SMS: 通过短信查找通知拦截记录
  --user_name
    optional    string    query    用户名
```

## 请求示例

1. 执行 `hcloud Workspace ListNotificationRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListNotificationRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_name": "value",
    "desktop_pool_name": "value",
    "limit": 1,
    "offset": 1,
    "query_type": "value",
    "sort_field": "value",
    "sort_type": "value",
    "type": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Workspace ListNotificationRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  notification_records.[N].project_id
    string    项目id
  notification_records.[N].type
    string    发送SMN类型:EMAIL-邮件、SMS-短信
  notification_records.[N].user_name
    string    用户名
  notification_records.[N].desktop_name
    string    桌面名
  notification_records.[N].desktop_pool_name
    string    桌面池名称
  notification_records.[N].result
    string    发送结果
  notification_records.[N].error_message
    string    报错信息
  notification_records.[N].operate_time
    string    操作时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "notification_records": [
    {
      "desktop_name": "desktop",
      "error_message": "经检测,您提供的zhangsan,desktop信息违反了相关法律条款,请检查并修改后再尝试发送。",
      "operate_time": "2025-04-15T01:40:23.584Z",
      "project_id": "20b726affecc4411bcdc49a66e3e8f63",
      "result": "FAIL",
      "type": "EMAIL",
      "user_name": "zhangsan"
    },
    {
      "desktop_pool_name": "desktopPool",
      "error_message": "经检测,您提供的lisi,desktopPool信息违反了相关法律条款,请检查并修改后再尝试发送。",
      "operate_time": "2025-09-15T01:40:23.584Z",
      "project_id": "20b726affecc4411bcdc49a66e3e8f63",
      "result": "FAIL",
      "type": "SMS",
      "user_name": "lisi"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

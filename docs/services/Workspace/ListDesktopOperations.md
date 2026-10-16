# ListDesktopOperations

查询桌面关键事件列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/screen-records/{{record_id}}/os-operations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_id
    required    string    path    录屏记录UUID。
  --event_data
    optional    string    query    事件内容。
  --event_id
    optional    string    query    事件ID。
    - APP_START：应用程序启动
    - APP_STOP：应用程序结束
    - APP_CRASH：应用程序异常退出
    - APP_HANG：应用程序无响应
    - APP_INSTALL：应用安装
    - APP_UNINSTALL：应用卸裁
    - FILE_CREATE：文件创建
    - FILE_DELETE：文件删除
    - FILE_RENAME：文件改名
    - HDP_FILE：文件重定向
    - HDP_USB：USB插拔事件
    - HDP_CLIPBOARD：剪切板操作
    - HDP_INPUTIDLE：空闲无操作
    - HDP_PRINT：文件打印
  --event_level
    optional    string    query    事件级别。
    - INFO：提示。
    - ALARM：告警。
    - ERROR：异常。
  --event_type
    optional    string    query    事件类型。
    - APP：应用监控。
    - FILE：文件监控。
    - REG：注册表监控。
    - HDP：协议行为监控。
  --limit
    optional    integer    query    用于分页查询，返回录屏记录数量的限制。默认100。范围0~1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopOperations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopOperations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "record_id": "value"
  },
  "query": {
    "event_data": "value",
    "event_id": "value",
    "event_level": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListDesktopOperations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operations.[N].id
    string    主键UUID。
  operations.[N].project_id
    string    项目ID。
  operations.[N].desktop_id
    string    桌面ID。
  operations.[N].screen_record_id
    string    录屏记录ID。
  operations.[N].username
    string    用户名。
  operations.[N].event_type
    string    事件类型。
    - APP：应用监控。
    - FILE：文件监控。
    - REG：注册表监控。
    - HDP：协议行为监控。
  operations.[N].event_level
    string    事件级别。
    - INFO：提示。
    - ALARM：告警。
    - ERROR：异常。
  operations.[N].event_id
    string    事件ID。
    - APP_START：应用程序启动
    - APP_STOP：应用程序结束
    - APP_CRASH：应用程序异常退出
    - APP_HANG：应用程序无响应
    - APP_INSTALL：应用安装
    - APP_UNINSTALL：应用卸裁
    - FILE_CREATE：文件创建
    - FILE_DELETE：文件删除
    - FILE_RENAME：文件改名
    - HDP_FILE：文件重定向
    - HDP_USB：USB插拔事件
    - HDP_CLIPBOARD：剪切板操作
    - HDP_INPUTIDLE：空闲无操作
    - HDP_PRINT：文件打印
  operations.[N].event_data
    string    事件内容。
  operations.[N].operation_time
    string    操作时间（2024-10-15T11:04:41.263Z）。
  operations.[N].relative_start_time
    integer    相对于视频开始的时间（秒）。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operations": [
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315958",
      "event_data": "启动welink",
      "event_id": "APP_START",
      "event_level": "提示",
      "event_type": "APP",
      "id": "8ac225c2781f230a01781f29b2e7xxxx",
      "operation_time": "2024-03-12 12:02:01",
      "relative_start_time": 16,
      "screen_record_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b31111",
      "username": "chenxxx"
    },
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315959",
      "event_data": "删除文件",
      "event_id": "FILE_DELETE",
      "event_level": "异常",
      "event_type": "FILE",
      "id": "8ac225c2781edb0d01781edde3f4xxxx",
      "operation_time": "2024-03-12 12:02:01",
      "relative_start_time": 16,
      "screen_record_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b32222",
      "username": "wanghaha"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

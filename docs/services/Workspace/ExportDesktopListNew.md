# ExportDesktopListNew

导出桌面列表的excel文件。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/desktops/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --language
    required    string    query    语言。
    
    - zh_CN：中文
    - en_US：英文
  --charge_mode
    optional    string    query    计费模式，0：包周期，1：按需。
  --computer_name
    optional    string    query    桌面名。
  --computer_names
    optional    array<string>    query    桌面名列表
  --connection_status_version
    optional    string    query    连接状态版本，默认值为OLD。
    - NEW：新版本
    - OLD：老版本
  --desktop_id
    optional    string    query    桌面ID。
  --desktop_ip
    optional    string    query    桌面IP地址。
  --desktop_type
    optional    string    query    桌面类型，为空时查所有桌面。
    - DEDICATED：普通桌面，包括专享桌面、专属桌面等
    - POOLED：池桌面，即桌面池里的桌面
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --image_id
    optional    string    query    镜像ID。
  --in_maintenance_mode
    optional    boolean    query    按照维护模式过滤。
  --include_pool
    optional    boolean    query    是否只导出桌面池桌面。
    - true：只导出桌面池桌面，此时可配合pool_name、pool_type、pool_in_maintenance_mode过滤参数对桌面池进行过滤
    - false：只导出普通桌面，忽略其他pool_name、pool_type、pool_in_maintenance_mode过滤参数参数
  --pool_enterprise_project_id
    optional    string    query    按照企业项目ID过滤桌面池。
  --pool_id
    optional    string    query    桌面池ID,多个桌面池ID用逗号隔开。
  --pool_in_maintenance_mode
    optional    boolean    query    按照维护状态过滤。
  --pool_name
    optional    string    query    桌面池名称。
  --pool_type
    optional    string    query    桌面池类型，DYNAMIC：动态池，STATIC：静态池。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - created 创建时间。
    - computer_name 桌面名称。
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --status
    optional    string    query    桌面状态。
    
    - ACTIVE：运行中。
    - SHUTOFF：关机。
    - ERROR：异常。
    - HIBERNATED：休眠。
  --subnet_id
    optional    string    query    桌面的子网ID。
  --tag
    optional    string    query    桌面的标签。标签的键和标签的值用”=”连接。
  --user_attached
    optional    boolean    query    是否分配了用户。
  --user_names
    optional    array<string>    query    桌面所属用户，批量筛选，最多不超过100个用户。
  --without_any_tag
    optional    boolean    query    是否过滤不带标签的桌面，为true时只返回不带任何标签的桌面。
```

## 请求示例

1. 执行 `hcloud Workspace ExportDesktopListNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportDesktopListNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "connection_status_version": "value",
    "desktop_id": "value",
    "desktop_ip": "value",
    "desktop_type": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "in_maintenance_mode": true,
    "include_pool": true,
    "language": "value",
    "pool_enterprise_project_id": "value",
    "pool_id": "value",
    "pool_in_maintenance_mode": true,
    "pool_name": "value",
    "pool_type": "value",
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_attached": true,
    "user_names": [
      "value1"
    ],
    "without_any_tag": true
  }
}
```

```bash
hcloud Workspace ExportDesktopListNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListInstances

查询IDE实例列表

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --is_temporary
    optional    boolean    query    是否页面显示（以标签配置为准）
  --label
    optional    string    query    标签
  --limit
    optional    integer    query    每页显示的条目数量 10/15/30
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询
  --search
    optional    string    query    关键字查询(根据实例名，描述模糊查询)
  --sort_dir
    optional    string    query    排序方式 asc/desc
  --sort_key
    optional    string    query    排序字段。
    display_name 实例名、status状态、pvc_quantity 存储容量、created_time
    创建时间、stack_id 技术栈
```

## 请求示例

1. 执行 `hcloud CloudIDE ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "is_temporary": true,
    "label": "value",
    "limit": 1,
    "offset": 1,
    "search": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CloudIDE ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.empty
    boolean    是否为空
  instances.items.[N].arch
    string    cpu架构 x86|arm
  instances.items.[N].attributes.cpu_limit
    string    cpu限制
  instances.items.[N].attributes.memory_limit_bytes
    string    内存限制
  instances.items.[N].attributes.pvc_quantity
    string    pvc规格
  instances.items.[N].cpu_memory
    string    cpu规格.arm架构支持4U8G，x86架构支持1U1G,2U4G,2U8G
    与技术栈配置的规格对应，可通过技术栈管理ListStacks接口获取。如果标签不为空，以标签配置的技术栈规格为准。
    quantum技术栈，x86架构cpu规格为2U8G;其他技术栈，x86架构cpu规格为1U1G,2U4G
  instances.items.[N].created_time
    string    创建时间
  instances.items.[N].description
    string    描述
  instances.items.[N].display_name
    string    实例名。
    可以输入中文、数字、字母、下划线、点、破折号。长度介于3-100之间
  instances.items.[N].domain_name
    string    租户名
  instances.items.[N].id
    string    id
  instances.items.[N].is_temporary
    boolean    是否页面显示（以标签配置为准）
  instances.items.[N].label
    string    标签
  instances.items.[N].link
    string    链接
  instances.items.[N].name
    string    名称
  instances.items.[N].organization_id
    string    租户id（对应华为云帐号的domainId）
  instances.items.[N].owner_id
    string    用户id
  instances.items.[N].owner_name
    string    用户名
  instances.items.[N].platform_id
    integer    平台ID
  instances.items.[N].private
    boolean    是否私有平台
  instances.items.[N].pvc_quantity
    string    PVC规格 5GB|10GB|20GB
  instances.items.[N].refresh_interval
    integer    自动休眠时长。
    arm架构,自动休眠时长只能设置成30，60。x86架构可取值为30，60，240，1440和-1。除-1外，其它值的单位为“分钟”。实例无操作超过自动休眠时长后，将会被暂停（已保存的数据不会被删除）。-1表示实例不会自动停止
  instances.items.[N].region
    string    区域
  instances.items.[N].server_map.{*}
    string    server
  instances.items.[N].server_url
    string    服务链接
  instances.items.[N].stack_id
    string    技术栈ID，通过技术栈管理ListStacks接口获取。
  instances.items.[N].status
    string    实例状态 。
    - INIT 初始化
    - STARTING 启动中
    - RUNNING 运行中
    - STOPPING 停止中
    - STOPPED 已停止
    - DELETING 删除中
    - DELETED 已删除
    - DELETE_FAILED 删除失败
  instances.items.[N].updated_time
    string    更新时间
  instances.items.[N].visitor_id
    string    访问者id
  instances.items.[N].visitor_name
    string    访问者名称
  instances.items.[N].visitor_domain_name
    string    访问者租户名称
  instances.items_before
    integer    偏移量，表示从此偏移量开始查询
  instances.size
    integer    每页显示的条目数量
  instances.total_items_count
    integer    总数
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": {
    "empty": false,
    "items": [
      {
        "arch": "x86",
        "attributes": {
          "cpu_limit": "2",
          "memory_limit_bytes": "4294967296",
          "pvc_quantity": "5Gi"
        },
        "cpu_memory": "2U4G",
        "created_time": "2020-01-06 15:25:04",
        "description": "ddd",
        "display_name": "test001",
        "domain_name": "IAM_DOMAIN_NAME_A",
        "id": "instancewrqztsgn12imjq7e",
        "is_temporary": false,
        "name": "ide-instance4xceoej8vvpn32lx",
        "organization_id": "6251b1ee539f4c02ad4b83daeda81633...",
        "owner_id": "d78cbac186b744899480f25bd022f...",
        "owner_name": "ide_owner_name",
        "platform_id": 1,
        "private": false,
        "pvc_quantity": "5GB",
        "refresh_interval": 30,
        "region": "cn-north-7",
        "stack_id": "java",
        "status": "STOPPED",
        "updated_time": "2020-03-17 15:21:36",
        "visitor_domain_name": "IAM_DOMAIN_NAME_B",
        "visitor_id": "c78cbac186b744899480f25bd022f...",
        "visitor_name": "ide_visitor_name"
      }
    ],
    "items_before": 0,
    "size": 10
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

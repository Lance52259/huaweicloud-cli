# ShowInstance

查询某个IDE实例

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例id
```

## 请求示例

```bash
hcloud CloudIDE ShowInstance --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance.arch
    string    cpu架构 x86|arm
  instance.attributes.cpu_limit
    string    cpu限制
  instance.attributes.memory_limit_bytes
    string    内存限制
  instance.attributes.pvc_quantity
    string    pvc规格
  instance.cpu_memory
    string    cpu规格.arm架构支持4U8G，x86架构支持1U1G,2U4G,2U8G
    与技术栈配置的规格对应，可通过技术栈管理ListStacks接口获取。如果标签不为空，以标签配置的技术栈规格为准。
    quantum技术栈，x86架构cpu规格为2U8G;其他技术栈，x86架构cpu规格为1U1G,2U4G
  instance.created_time
    string    创建时间
  instance.description
    string    描述
  instance.display_name
    string    实例名。
    可以输入中文、数字、字母、下划线、点、破折号。长度介于3-100之间
  instance.domain_name
    string    租户名
  instance.id
    string    id
  instance.is_temporary
    boolean    是否页面显示（以标签配置为准）
  instance.label
    string    标签
  instance.link
    string    链接
  instance.name
    string    名称
  instance.organization_id
    string    租户id（对应华为云帐号的domainId）
  instance.owner_id
    string    用户id
  instance.owner_name
    string    用户名
  instance.platform_id
    integer    平台ID
  instance.private
    boolean    是否私有平台
  instance.pvc_quantity
    string    PVC规格 5GB|10GB|20GB
  instance.refresh_interval
    integer    自动休眠时长。
    arm架构,自动休眠时长只能设置成30，60。x86架构可取值为30，60，240，1440和-1。除-1外，其它值的单位为“分钟”。实例无操作超过自动休眠时长后，将会被暂停（已保存的数据不会被删除）。-1表示实例不会自动停止
  instance.region
    string    区域
  instance.server_map.{*}
    string    server
  instance.server_url
    string    服务链接
  instance.stack_id
    string    技术栈ID，通过技术栈管理ListStacks接口获取。
  instance.status
    string    实例状态 。
    - INIT 初始化
    - STARTING 启动中
    - RUNNING 运行中
    - STOPPING 停止中
    - STOPPED 已停止
    - DELETING 删除中
    - DELETED 已删除
    - DELETE_FAILED 删除失败
  instance.updated_time
    string    更新时间
  instance.visitor_id
    string    访问者id
  instance.visitor_name
    string    访问者名称
  instance.visitor_domain_name
    string    访问者租户名称
  status
    string    状态
  bundle_url
    string    静态资源链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance": {
    "arch": "x86",
    "attributes": {
      "cpu_limit": "1",
      "memory_limit_bytes": "1073741824",
      "pvc_quantity": "5Gi"
    },
    "cpu_memory": "1U1G",
    "created_time": "2020-01-07 11:25:56",
    "description": "aaa",
    "display_name": "chen002",
    "domain_name": "IAM_DOMAIN_NAME_A",
    "id": "instancewc0yk05c8y6jov0v",
    "is_temporary": false,
    "name": "ide_instance8bmjgqx6vfrb9e9n",
    "organization_id": "6251b1ee539f4c02ad4b83daeda81633...",
    "owner_id": "d78cbac186b744899480f25bd022f...",
    "owner_name": "ide_owner_name",
    "platform_id": 1,
    "private": false,
    "pvc_quantity": "5GB",
    "refresh_interval": 30,
    "region": "cn-north-7",
    "stack_id": "python",
    "status": "STOPPED",
    "updated_time": "2020-03-20 17:14:00",
    "visitor_domain_name": "IAM_DOMAIN_NAME_B",
    "visitor_id": "c78cbac186b744899480f25bd022f...",
    "visitor_name": "ide_visitor_name"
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

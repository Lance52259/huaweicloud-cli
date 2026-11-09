# CreateInstance

创建IDE实例

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/{{org_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --org_id
    required    string    path    租户id（对应华为云帐号的domainId）
  --cpu_memory
    required    string    body    cpu规格.arm架构支持4U8G，x86架构支持1U1G,2U4G,2U8G
    与技术栈配置的规格对应，可通过技术栈管理ListStacks接口获取。如果标签不为空，以标签配置的技术栈规格为准。
    quantum技术栈，x86架构cpu规格为2U8G;其他技术栈，x86架构cpu规格为1U1G,2U4G
  --display_name
    required    string    body    实例名。
    可以输入中文、数字、字母、下划线、点、破折号。长度介于3-100之间
  --pvc_quantity
    required    string    body    PVC规格 5GB|10GB|20GB
  --refresh_interval
    required    string    body    自动休眠时长。
    arm架构,自动休眠时长只能设置成30，60。x86架构可取值为30，60，240，1440和-1。除-1外，其它值的单位为“分钟”。实例无操作超过自动休眠时长后，将会被暂停（已保存的数据不会被删除）。-1表示实例不会自动停止
  --stack_id
    required    string    body    技术栈ID，通过技术栈管理ListStacks接口获取。
  --agent_id
    optional    string    body    代理商id，教程活动场景下使用
  --arch
    optional    string    body    cpu架构 x86|arm
  --description
    optional    string    body    描述
  --instance_domain_id
    optional    string    body    实例授权用户租户ID
  --instance_user_id
    optional    string    body    实例授权用户ID
  --is_temporary
    optional    boolean    body    是否页面显示（以标签配置为准）
  --label_tag
    optional    string    body    实例标签（不同的第三方需要和CodeArtsIDEOnline服务共同设定标签），不传默认为default
  --plugin_enable_list.[N]
    optional    array<string>    body    预装插件列表
  --plugin_vars.{*}
    optional    string    body    预装插件参数，请注意敏感信息保护，若涉及敏感信息，请自行加密
  --port_id
    optional    string    body    云服务器对应的portId，小网连接ecs的场景下使用
  --private_ip
    optional    string    body    云服务器ip，小网连接ecs的场景下使用
  --repository_id
    optional    integer    body    解放号的仓库id，解放号场景下使用
  --task_type
    optional    string    body    任务类型，教程活动场景下使用
  --token
    optional    string    body    解放号的token，解放号场景下使用
  --vpc_id
    optional    string    body    云服务器对应的vpcId，小网连接ecs的场景下使用
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_id": "xxx",
    "arch": "x86",
    "cpu_memory": "2U4G",
    "description": "test",
    "display_name": "test",
    "instance_domain_id": "string",
    "instance_user_id": "string",
    "is_temporary": false,
    "label_tag": "string",
    "plugin_enable_list": [
      {}
    ],
    "plugin_vars": {
      "{*}": "value"
    },
    "port_id": "4152b10c-2a5e-4301-965d-1d07dd569a7c",
    "private_ip": "192.168.63.204",
    "pvc_quantity": "5GB",
    "refresh_interval": "30",
    "repository_id": 2066,
    "stack_id": "all",
    "task_type": "DAILY",
    "token": "bb34feba-8e92-41a6-a4be-7be8c5a3854a",
    "vpc_id": "ce097f0f-7456-400a-85df-19387c452d92"
  },
  "path": {
    "org_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.link
    string    链接
  result.arch
    string    cpu架构 x86|arm
  result.id
    string    实例id
  result.private
    boolean    是否私有平台
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "arch": "x86",
    "id": "mpdrao",
    "link": "https://****/cloudide/loading?instanceId=mpdrao",
    "private": false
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

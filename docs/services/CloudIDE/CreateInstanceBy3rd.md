# CreateInstanceBy3rd

创建IDE实例

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_label
    optional    string    query    实例标签（不同的第三方需要和CodeArtsIDEOnline服务共同设定标签）。不传默认为classroom
  --cpu_memory
    required    string    body    cpu规格.arm架构支持4U8G，x86架构支持1U1G,2U4G,2U8G
    与技术栈配置的规格对应，可通过技术栈管理ListStacks接口获取。如果标签不为空，以标签配置的技术栈规格为准。
    quantum技术栈，x86架构cpu规格为2U8G;其他技术栈，x86架构cpu规格为1U1G,2U4G
  --instance_name
    required    string    body    实例名。
    可以输入中文、数字、字母、下划线、点、破折号。长度介于3-100之间
  --pvc_quantity
    required    string    body    PVC规格 5GB|10GB|20GB
  --stack_id
    required    string    body    技术栈ID，通过技术栈管理ListStacks接口获取。
  --arch
    optional    string    body    cpu架构 x86|arm
  --description
    optional    string    body    描述。长度不操过100个字符
  --instance_user_domain_id
    optional    string    body    租户id（对应华为云帐号的domainId）
  --instance_user_id
    optional    string    body    用户id
  --is_temporary
    optional    boolean    body    是否页面显示（以标签配置为准）
  --plugins.[N].attribute
    optional    string    body    插件属性
  --plugins.[N].name
    optional    string    body    插件名
  --refresh_time
    optional    string    body    自动休眠时长。
    arm架构,自动休眠时长只能设置成30，60。x86架构可取值为30，60，240，1440和-1。除-1外，其它值的单位为“分钟”。实例无操作超过自动休眠时长后，将会被暂停（已保存的数据不会被删除）。-1表示实例不会自动停止。
```

## 请求示例

1. 执行 `hcloud CloudIDE CreateInstanceBy3rd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateInstanceBy3rd --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arch": "value",
    "cpu_memory": "value",
    "description": "value",
    "instance_name": "value",
    "instance_user_domain_id": "value",
    "instance_user_id": "value",
    "is_temporary": true,
    "plugins": [
      {
        "attribute": "value",
        "name": "value"
      }
    ],
    "pvc_quantity": "value",
    "refresh_time": "value",
    "stack_id": "value"
  },
  "query": {
    "instance_label": "value"
  }
}
```

```bash
hcloud CloudIDE CreateInstanceBy3rd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
    "link": "https://*****/cloudide/loading?instanceId=mpdrao",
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

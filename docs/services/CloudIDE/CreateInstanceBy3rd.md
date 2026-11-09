# CreateInstanceBy3rd

创建IDE实例

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE CreateInstanceBy3rd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateInstanceBy3rd --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "arch": "x86",
    "cpu_memory": "2U4G",
    "description": "test",
    "instance_name": "test",
    "instance_user_domain_id": "6251b1ee539f4c02ad4b83daeda81633",
    "instance_user_id": "0dc311a468024ad5bf18591c8361272a",
    "is_temporary": false,
    "plugins": [
      {
        "attribute": "string",
        "name": "string"
      }
    ],
    "pvc_quantity": "5GB",
    "refresh_time": "30",
    "stack_id": "all"
  },
  "query": {
    "instance_label": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE CreateInstanceBy3rd --cli-profile=profileName --cli-jsonInput=request.json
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

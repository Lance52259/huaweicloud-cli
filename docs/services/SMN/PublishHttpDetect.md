# PublishHttpDetect

基于主题发送http/https探测消息，探测当前http/https 终端是否可用，SMN出口是否能够正常访问该终端。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/detection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --endpoint
    required    string    body    待探测的终端地址，当前仅支持以http:// 或https://开头，不可为空
  --protocol
    required    string    body    协议类型，当前仅支持http/https，不可为空
  --extension.header.{*}
    optional    string    body    header应满足如下要求：
    1. key值限定为：包含英文字母([A-Za-z])、数字([0-9])、中划线(-)hyphens，中划线不得作为开头和结尾，不得连续出现。
    2. K/V不得超过10个
    3. key需要以字母开头，不能以"x-smn"开头，正确示例:abc,x-abc
    4. 所有K/V长度总和不得超过1024个字符
    5. key不区分大小写
    6. key值不可重复
    7. value值限定为ASCII码，不支持中文或其他Unicode，支持空格
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMN PublishHttpDetect --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN PublishHttpDetect --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "endpoint": "http://172.20.0.51:32000/http_notify",
    "extension": {
      "header": {
        "{*}": "value"
      }
    },
    "protocol": "http"
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMN PublishHttpDetect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  task_id
    string    探测任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "adc82efa7e0042899722531681b1959a",
  "task_id": "adc82efa7e0042899722531681b1959a"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00011004",
  "error_msg": "Parameter: Extension is invalid. Http header key is invalid.",
  "request_id": "373cdb9696e44454832ea02e61a2c689"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

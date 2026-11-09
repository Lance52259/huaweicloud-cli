# UpdateStream

该接口用于更新视频流的详情，包括RTMP以及HTTP-FLV类型视频流。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/streams/{{stream_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --stream_name
    required    string    path    视频流名称
  --access_key
    optional    string    body    RTMP视频流绑定的秘钥Access Key。
  --access_type
    optional    string    body    视频接入类型，例如HTTP-FLV、RTMP等，不区分大小写。当视频流处于ACTIVE状态时，不允许修改该项。
  --description
    optional    string    body    视频流的描述信息。
  --encode_type
    optional    string    body    视频流编码格式，当前支持H264，不区分大小写。
  --share_type
    optional    string    body    视频流共享类型。
    - PRIVATE：非共享。
    - PUBLIC：共享。
    
    不区分大小写。
  --state
    optional    string    body    视频流状态,可选值如下。
    - ACTIVE：表示已激活。
    - STOPPED：表示已停用。
  --tag.[N].key
    optional    string    body    标签的键。最大长度为36个UNICODE字符（一-鿿），可以包含大小写字母、数字、中划线（-）或者下划线（_），不能包含其他的特殊字符。
  --tag.[N].value
    optional    string    body    标签的值。最大长度为43个UNICODE字符（一-鿿），可以包含大小写字母、数字、点（.）、中划线（-）或者下划线（_），不能包含其他的特殊字符，也可以为空字符串。
  --url
    optional    string    body    HTTP-FLV视频流的拉流地址。URL必须是http或https协议的合法URL。格式要求：以“http://”或“https://”开头的字符串，例如“http://xxxx.xxx”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VIS UpdateStream --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS UpdateStream --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_key": "ALKJOWLKJSDNFGO******KSJDF",
    "access_type": "RTMP",
    "description": "",
    "encode_type": "H264",
    "share_type": "PRIVATE",
    "state": "STOPPED",
    "tag": [
      {
        "key": "group",
        "value": "number1"
      }
    ],
    "url": "https://xxxxxxxx.com/live"
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIS UpdateStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    处理成功时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "Invalid request parameter, url can not be null or empty when access type is HTTP-FLV."
}
```

## 常见错误码

该云服务暂无内置错误码数据。

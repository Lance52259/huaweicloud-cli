# AddBridge

应用服务器可调用此接口在物联网平台创建一个网桥，仅在创建后的网桥才可以接入物联网平台。
- 一个实例最多支持20个网桥。
- 仅**标准版实例、企业版实例**支持该接口调用，基础版不支持。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/bridges`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --bridge_name
    required    string    body    网桥名称。**取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --bridge_id
    optional    string    body    网桥ID。**取值范围**：长度不超过36，只允许字母、数字、_-字符的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA AddBridge --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA AddBridge --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
    "bridge_name": "dianabridge"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA AddBridge --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  bridge_id
    string    网桥ID，用于唯一标识一个网桥。在注册网桥时直接指定，或者由物联网平台分配获得。
  bridge_name
    string    网桥名称。
  auth_info.auth_type
    string    鉴权类型。当前支持密钥认证接入(SECRET)。使用密钥认证接入方式(SECRET)填写secret字段，不填写auth_type默认为密钥认证接入方式(SECRET)。
  auth_info.secret
    string    网桥密钥，认证类型使用密钥认证接入(SECRET)可填写该字段。
  create_time
    string    在物联网平台注册网桥的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "auth_info": {
    "auth_type": "SECRET",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c"
  },
  "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "bridge_name": "dianabridge"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

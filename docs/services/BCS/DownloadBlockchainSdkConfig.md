# DownloadBlockchainSdkConfig

下载指定服务实例SDK配置文件

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/blockchains/{{blockchain_id}}/sdk-cfg`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    blockchainID
  --cert_path
    required    string    body    SDK配置文件存放路径
  --chaincode_name
    required    string    body    链代码名称，以小写字母开头，支持小写字母和数字，长度6-25位
  --channel_name
    required    string    body    通道名称
  --peer_orgs.{*}.[N]
    required    array<string>    body    key：组织名，value：该组织下需要下载的peer节点信息，peer节点请按照0,1,2的顺序升序填写
  --channel_chaincode.{*}.[N]
    optional    array<string>    body    key：通道名称，value：该通道对应的链代码数组
  --is_multi_chan
    optional    boolean    body    是否是多通道请求，如此处设成true则必须传入channel_chaincode，chaincode_name和channel_name设为空即可
  --union_info.{*}.[N]
    optional    array<string>    body    key：联盟成员名称，value：该联盟成员peer组织名称hash值数组
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCS DownloadBlockchainSdkConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS DownloadBlockchainSdkConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cert_path": "string",
    "chaincode_name": "string",
    "channel_chaincode": {
      "{*}": [
        {}
      ]
    },
    "channel_name": "string",
    "is_multi_chan": true,
    "peer_orgs": {
      "{*}": [
        {}
      ]
    },
    "union_info": {
      "{*}": [
        {}
      ]
    }
  },
  "path": {
    "blockchain_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCS DownloadBlockchainSdkConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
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
  "error_code": "BCS.4006005",
  "error_msg": "keyType error, keyType: blok not supported"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

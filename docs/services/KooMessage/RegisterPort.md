# RegisterPort

注册通道号。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/ports`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --authorization_files.[N]
    required    array<string>    body    授权证明图片资源，支持jpg、bmp、png和jpeg格式，全部图片总大小不超过4M，最多支持5张。参数格式为：*资源ID:资源URL*，样例：3d214a61672846f88ad77597f935cccc:AimSauploadService/272957b708ac4891a6d5282ccd2175cccc.png。
    > 资源ID与资源URL对应上传智能信息服务号图片资源API返回的resource_id和resource_url。
  --port
    required    string    body    通道号。
    - port_type=5时 ，长度必须为5
    - port_type=1或3，长度在21位内
  --port_type
    required    integer    body    通道号类型。
    - 1：普通
    - 3：前缀号段
    - 5：后缀号段
  --sign.[N]
    required    array<string>    body    签名列表，最大长度为5。单个签名长度为2-18。
  --sign_check
    required    integer    body    是否需要校验。
    
    - 0：不校验 
    - 1：校验签名
    
    > 当port_type为3或者5时，sign_check必须为1。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage RegisterPort --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage RegisterPort --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authorization_files": [
      {}
    ],
    "port": "6e954dcb2ab54763b0d85ffd6bdf1ae18",
    "port_type": 1,
    "sign": [
      {}
    ],
    "sign_check": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage RegisterPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.data.port
    string    通道号。
  data.data.port_type
    integer    通道号类型。
    - 1：普通
    - 3：前缀号段
    - 5：后缀号段
  data.data.sign.[N]
    array<string>    签名列表，最大长度为5。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": {
      "port": "8822053111111",
      "port_type": 1,
      "sign": [
        "华为云KooMessage"
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

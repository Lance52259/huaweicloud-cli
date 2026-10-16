# RegisterPort

注册通道号。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud KooMessage RegisterPort --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage RegisterPort --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "authorization_files": [
      {}
    ],
    "port": "value",
    "port_type": 1,
    "sign": [
      {}
    ],
    "sign_check": 1
  }
}
```

```bash
hcloud KooMessage RegisterPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

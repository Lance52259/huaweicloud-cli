# DisassociateGlobalConnectionBandwidthInstance

全域互联带宽解绑实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcb/gcbandwidths/{{id}}/disassociate-instance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
  --gcbandwidths.[N]
    required    object    body    全域互联带宽解绑实例详细信息。
  --gcbandwidths.[N].project_id
    required    string    body    功能说明：实例所在region对应的projectId。
  --gcbandwidths.[N].resource_id
    required    string    body    功能说明：实例ID。
    取值范围：1-36个字符，支持数字、字母、_(下划线)、-（中划线）
  --gcbandwidths.[N].resource_type
    required    string    body    功能说明：实例类型。
  --gcbandwidths.[N].region_id
    optional    string    body    功能说明：实例所在region，不填默认"global"。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "gcbandwidths": [
      {
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gcbandwidths": [
    {
      "message": "",
      "project_id": "XXX",
      "region_id": "global",
      "resource_id": "37289f8a-8fd2-4eff-a6c4-f3b94bdbb1bc",
      "resource_type": "GEIP",
      "result": "success"
    }
  ],
  "request_id": "1b90e4762e3090961a30ca3a712dc0ed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

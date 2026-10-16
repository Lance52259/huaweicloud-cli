# DisassociateGlobalConnectionBandwidthInstance

全域互联带宽解绑实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcb/gcbandwidths/{{id}}/disassociate-instance`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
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

1. 执行 `hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

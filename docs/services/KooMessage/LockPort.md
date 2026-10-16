# LockPort

通道号绑定服务号。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/ports/associate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ext_port_id
    required    string    body    关联通道号ID，取通道号列表返回的ID。
  --port
    required    string    body    通道号。
    - port_type=5时，长度必须为5
    - port_type=1或3，长度在21位内
  --province
    required    string    body    绑定的地区，不允许传入重叠地区。地区取值见《地区名称列表》。
  --pub_id
    required    string    body    服务号ID。
  --sign.[N]
    required    array<string>    body    绑定签名，必须是该端口号签名的子集。单个签名长度为2-18。
```

## 请求示例

1. 执行 `hcloud KooMessage LockPort --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage LockPort --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ext_port_id": "value",
    "port": "value",
    "province": "value",
    "pub_id": "value",
    "sign": [
      {}
    ]
  }
}
```

```bash
hcloud KooMessage LockPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.message
    string    信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "message": "成功"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

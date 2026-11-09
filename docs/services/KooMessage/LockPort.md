# LockPort

通道号绑定服务号。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/ports/associate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage LockPort --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage LockPort --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ext_port_id": "38083332fd3b472d929d2db28f915548",
    "port": "port",
    "province": "广东省",
    "pub_id": "044c1bf88e391204c92746ee502109cb",
    "sign": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage LockPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

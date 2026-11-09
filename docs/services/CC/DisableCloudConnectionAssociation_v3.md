# DisableCloudConnectionAssociation

禁用云连接关联。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/disable-association`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cloud_connection_id
    required    string    path    云连接的ID。
  --domain_id
    required    string    path    账号ID。
  --association.attachment_id
    required    string    body    云连接的attachmentId。
  --association.segment_id
    required    string    body    云连接的平面Id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC DisableCloudConnectionAssociation/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC DisableCloudConnectionAssociation/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "association": {
      "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "segment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
    }
  },
  "path": {
    "cloud_connection_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC DisableCloudConnectionAssociation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  association.id
    string    实例ID。
  association.domain_id
    string    实例所属账号ID。
  association.cloud_connection_id
    string    云连接实例ID。
  association.attachment_id
    string    云连接的attachmentId。
  association.segment_id
    string    云连接的平面Id。
  association.state
    string    云连接关联状态。
    - AVAILABLE (可用)
    - CREATING (创建中)
    - UPDATING (更新中)
    - DELETING (删除中)
    - FAILED (失败)
    - DELETED (已删除)
  association.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  association.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "association": {
    "attachment_id": "8beadcb2-9d39-4a69-adeb-be7b42a88f9f",
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "created_at": "2024-06-05T07:08:09.479Z",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "segment_id": "fec6b8c2-e4f7-4aa0-99f2-3f21061ee533",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

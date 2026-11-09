# BatchRebuildDesktopsSystemDisk

批量重建桌面系统盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/rebuild`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    required    array<string>    body    计算机id列表。
  --image_id
    required    string    body    模板ID。
  --image_type
    required    string    body    镜像类型
    - 公共镜像：gold
    - 私有镜像：private
    - 市场镜像：market
  --delay_time
    optional    integer    body    立即重建时给用户预留的保存数据的时间（单位：分钟）。
  --encrypt_type
    optional    string    body    加密类型。
    - KEEP：保持原有加密状态
    - UNENCRYPTED：不加密
    - ENCRYPTED：加密（需同步上传kms_id）
  --enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --kms_id
    optional    string    body    密钥ID，encrypt_type为ENCRYPTED时必传。
  --message
    optional    string    body    下发重建系统盘任务时，给用户发送的提示信息。
  --order_id
    optional    string    body    订单ID，包周期桌面重建系统盘，涉及收费镜像时需传。
  --os_type
    optional    string    body    os类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace BatchRebuildDesktopsSystemDisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchRebuildDesktopsSystemDisk --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "delay_time": 0,
    "desktop_ids": [
      {}
    ],
    "encrypt_type": "KEEP",
    "enterprise_project_id": "string",
    "handle_type": "string",
    "image_id": "string",
    "image_type": "string",
    "kms_id": "string",
    "message": "string",
    "order_id": "string",
    "os_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace BatchRebuildDesktopsSystemDisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码。
  error_msg
    string    错误描述。
  error_detail
    string    错误详情。
  encoded_authorization_message
    string    加密后的详细拒绝原因，用户可以自行调用STS服务的decode-authorization-message接口进行解密。
  job_id
    string    重建系统盘总任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

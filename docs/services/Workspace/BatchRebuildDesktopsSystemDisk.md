# BatchRebuildDesktopsSystemDisk

批量重建桌面系统盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/rebuild`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Workspace BatchRebuildDesktopsSystemDisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchRebuildDesktopsSystemDisk --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delay_time": 1,
    "desktop_ids": [
      {}
    ],
    "encrypt_type": "value",
    "enterprise_project_id": "value",
    "handle_type": "value",
    "image_id": "value",
    "image_type": "value",
    "kms_id": "value",
    "message": "value",
    "order_id": "value",
    "os_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchRebuildDesktopsSystemDisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

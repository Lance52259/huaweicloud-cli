# RebuildDesktopPool

桌面池重建系统盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/rebuild`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --image_id
    required    string    body    模板ID。
  --delay_time
    optional    integer    body    立即重建时给用户预留的保存数据的时间（单位：分钟）。
  --desktop_ids.[N]
    optional    array<string>    body    桌面id
  --encrypt_type
    optional    string    body    加密类型。
    - KEEP：保持原有加密状态
    - UNENCRYPTED：不加密
    - ENCRYPTED：加密（需同步上传kms_id）
  --handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --image_type
    optional    string    body    镜像类型。
  --is_fix
    optional    boolean    body    是否是修复行为，修复行为只修复镜像ID与桌面池镜像ID不一致的桌面，用于桌面池切换镜像失败场景的修复。
  --kms_id
    optional    string    body    密钥ID，encrypt_type为ENCRYPTED时必传。
  --message
    optional    string    body    下发重建系统盘任务时，给用户发送的提示信息。
  --os_type
    optional    string    body    os类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace RebuildDesktopPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace RebuildDesktopPool --skeleton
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
    "handle_type": "ONLY_FOR_EXPAND",
    "image_id": "string",
    "image_type": "string",
    "is_fix": true,
    "kms_id": "string",
    "message": "string",
    "os_type": "string"
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace RebuildDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    重建系统盘总任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# UploadWarehouseAppIcon

在应用仓库中上传图标文件。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-warehouse/apps/icon`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data
    optional    file    formData    应用图标，png格式，限制大小8KB。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp UploadWarehouseAppIcon --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UploadWarehouseAppIcon --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "data": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UploadWarehouseAppIcon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  appicon_store_path
    string    图标文件在obs桶经过cdn加速以后的地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "appicon_store_path": "http://workspace-apps-alpha.obs.cn-nor***huaweicloud.com/IUD21dTJ9kfrDSaKY4WanQZrqH4zjmS3/warehouse/app_icon/1715006247.png"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

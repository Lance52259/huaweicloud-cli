# ListDownloadAddress

查询下载地址列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/screen-records/download-address`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_ids.[N]
    optional    array<string>    body    录屏记录UUID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListDownloadAddress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDownloadAddress --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "record_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListDownloadAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  address.[N].id
    string    录屏记录（文件）UUID。
  address.[N].download_url
    string    下载地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "address": [
    {
      "download_url": "https://xxx.obs.cn-north-7.ulanqab.huawei.com/video_089b2f9a3dxxxx062f24c00ca4ed6los_wanghanhan_xxxxx.mp4",
      "id": "8ac225c2781f230a01781f29b2e7xxxx"
    },
    {
      "download_url": "https://xxx.obs.cn-north-7.ulanqab.huawei.com/video_089b2f9a3dxxxx062f24c00ca4ed6los_lihanhan_xxxxx.mp4",
      "id": "8ac225c2781edb0d01781edde3f4xxxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

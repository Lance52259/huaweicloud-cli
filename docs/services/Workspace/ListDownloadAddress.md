# ListDownloadAddress

查询下载地址列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/screen-records/download-address`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_ids.[N]
    optional    array<string>    body    录屏记录UUID。
```

## 请求示例

1. 执行 `hcloud Workspace ListDownloadAddress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDownloadAddress --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud Workspace ListDownloadAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

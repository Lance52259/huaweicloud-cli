# ExecuteUploadPpt

当前仅支持上传PDF，如有PPT请将PPT转化为PDF再进行上传，文件需小于10m；
该接口会将pdf每一页转换图片，并生成链接；
同一个视频同时最多支持50张插图。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human/video/{{video_id}}/upload/ppt`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --video_id
    required    string    path    视频id
  --file
    required    file    formData    ppt文件
```

## 请求示例

1. 执行 `hcloud CBS ExecuteUploadPpt --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS ExecuteUploadPpt --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "video_id": "value"
  }
}
```

```bash
hcloud CBS ExecuteUploadPpt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N]
    array<string>    图片链接列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "list": [
    {
      "id": "f8b08136-9537-4ff8-9261-282e9f5867ad",
      "name": "第一页",
      "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/9e0be414-5928-43b4-9585-cc7f36b0bde2.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668839765\u0026Signature=tNVBR9VLPxuN4qOdpJQTI2htvgc%3D"
    },
    {
      "id": "98559178-16c1-493b-98b9-c335884caaf3",
      "name": "第二页",
      "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/3c72b6c8-16d4-4c77-96d3-9e4a80cdcb28.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668839765\u0026Signature=fuGq9d4fX8FnhHMcNbrQ3wMTIa4%3D"
    },
    {
      "id": "225d7e8a-d29d-4ad5-b915-61aa32afb093",
      "name": "第三页",
      "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/f0967fc8-23af-40ba-87d1-79a360c22ce1.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668839765\u0026Signature=dtf9MdjzTV4Ok9Qq9W8cZtYWplE%3D"
    },
    {
      "id": "d5adb76e-9ad0-4393-a2a9-5c44e9b031d0",
      "name": "第四页",
      "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/7adeed52-7e42-43a9-b8b6-e844ad81056b.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668839766\u0026Signature=nOAGfNEeCiVwzb60Ky8BmsBbnjg%3D"
    },
    {
      "id": "4fea8fd5-6171-4b4a-80b6-db613ae1f9cc",
      "name": "第五页",
      "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/05c0690f-b330-4a0b-b632-5777dc4b73b4.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668839766\u0026Signature=GTsp1Iw1kkdPPrEoIZhc9R3pTWk%3D"
    },
    {
      "id": "764df339-3e0f-4f4e-ad97-e73d97928ce4",
      "name": "第六页",
      "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/ba583513-2dd8-412f-b1da-64f55e2d8618.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668839766\u0026Signature=lK5DXou38gUWXMRyErGjfBpaq%2Bw%3D"
    },
    {
      "id": "b8f090cc-fc69-4b4d-b3f9-4d920f9d6b1b",
      "name": "第七页",
      "url": "https://cbs-digital-human-cn-north-5.obs.cn-north-5.myhuaweicloud.com:443/6f2ef866c7d64901a99292f09b7d8647/9d0b5c8f-445c-479e-b091-76c3b454d21a/image/ce9464b5-01ff-4e68-b8a0-8549696923b1.PNG?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668839766\u0026Signature=kW3DfmEePGzIP51hBO5%2Fwkfpo%2B0%3D"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# DetectLiveFaceByFile

静默活体检测是基于人脸图片中可能存在的畸变、摩尔纹、反光、倒影、边框等信息，判断图片中的人脸是否来自于真人活体，有效抵御纸质翻拍照、电子翻拍照以及视频翻拍等各种攻击方式。静默活体检测支持单张图片，不支持多人脸图片。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`POST 01 /v1/{{project_id}}/live-detect-face`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。FRS支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。当前仅支持按需计费模式。
    
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用FRS服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用FRS服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用FRS服务，账单的企业项目会被分类到"default"中。
  --image_file
    required    file    formData    本地图片文件。上传文件时，请求格式为multipart。
```

## 请求示例

1. 执行 `hcloud FRS DetectLiveFaceByFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS DetectLiveFaceByFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "image_file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FRS DetectLiveFaceByFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.alive
    boolean    是否是活体。
  result.confidence
    number    置信度，取值范围0～1。
  result.picture
    string    检测出最大人脸的图片base64字符串。
  warning-list.[N].warningCode
    integer    警告ID。
  warning-list.[N].warningMsg
    string    告警消息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "alive": true,
    "confidence": 0.823,
    "picture": "/9j/4AAQSkZJRgABAQEAYABgAAD/2w..."
  },
  "warning-list": []
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0707",
  "error_msg": "Detect no face, check out your picture."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

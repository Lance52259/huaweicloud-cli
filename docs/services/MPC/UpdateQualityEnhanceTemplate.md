# UpdateQualityEnhanceTemplate

更新视频增强模板。

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/template/qualityenhance`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --template.template_description
    optional    string    body    模板描述，查询预置模板时才会返回。
  --template.template_name
    optional    string    body    模板名称。
  --template.video.video_contrast.brightness
    optional    string    body    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  --template.video.video_contrast.contrast
    optional    string    body    对比度调节的程度， 值越大， 对比度越高。
  --template.video.video_contrast.execution_order
    optional    integer    body    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  --template.video.video_contrast.name
    optional    string    body    对比度算法名称"hw-contrast"。
  --template.video.video_deblock.execution_order
    optional    integer    body    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  --template.video.video_deblock.name
    optional    string    body    去块算法名称"hw-deblock"。
  --template.video.video_denoise.execution_order
    optional    integer    body    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  --template.video.video_denoise.name
    optional    string    body    降噪算法名称"hw-denoise"、"waifu2x"。
  --template.video.video_saturation.execution_order
    optional    integer    body    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  --template.video.video_saturation.name
    optional    string    body    饱和度算法名称"“hw-saturation"。
  --template.video.video_saturation.saturation
    optional    string    body    饱和度调节的程度， 值越大， 饱和度越高。
  --template.video.video_sharp.amount
    optional    string    body    锐化的程度， 值越大，锐化越强。
  --template.video.video_sharp.execution_order
    optional    integer    body    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  --template.video.video_sharp.name
    optional    string    body    锐化算法名称"hw-sharp"。
  --template.video.video_superresolution.execution_order
    optional    integer    body    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  --template.video.video_superresolution.name
    optional    string    body    超分算法名称"hw-sr"。
  --template.video.video_superresolution.scale
    optional    string    body    超分倍数，取值范围是[2,8]，默认2。
  --template_id
    optional    integer    body    模板ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC UpdateQualityEnhanceTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC UpdateQualityEnhanceTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "template": {
      "template_description": "string",
      "template_name": "string",
      "video": {
        "video_contrast": {
          "brightness": "string",
          "contrast": "string",
          "execution_order": 0,
          "name": "string"
        },
        "video_deblock": {
          "execution_order": 0,
          "name": "string"
        },
        "video_denoise": {
          "execution_order": 0,
          "name": "string"
        },
        "video_saturation": {
          "execution_order": 0,
          "name": "string",
          "saturation": "string"
        },
        "video_sharp": {
          "amount": "string",
          "execution_order": 0,
          "name": "string"
        },
        "video_superresolution": {
          "execution_order": 0,
          "name": "string",
          "scale": "string"
        }
      }
    },
    "template_id": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC UpdateQualityEnhanceTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

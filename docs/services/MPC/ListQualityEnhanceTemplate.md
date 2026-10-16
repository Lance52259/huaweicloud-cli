# ListQualityEnhanceTemplate

查询用户自定义视频增强模板。
支持指定模板ID查询，或分页全量查询。模板ID，最多10个。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/template/qualityenhance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --page
    optional    integer    query    分页编号。查询指定“template_id”时，该参数无效。
    
    默认值：0。
  --size
    optional    integer    query    每页记录数。范围[1,100]，指定template_id时该参数无效
  --template_id
    optional    array<integer>    query    自定义转码模板ID，最多10个
```

## 请求示例

1. 执行 `hcloud MPC ListQualityEnhanceTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListQualityEnhanceTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "template_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud MPC ListQualityEnhanceTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_array.[N].template_id
    integer    模板ID。
  task_array.[N].template.template_name
    string    模板名称。
  task_array.[N].template.template_description
    string    模板描述，查询预置模板时才会返回。
  task_array.[N].template.video.video_denoise.name
    string    降噪算法名称"hw-denoise"、"waifu2x"。
  task_array.[N].template.video.video_denoise.execution_order
    integer    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  task_array.[N].template.video.video_sharp.name
    string    锐化算法名称"hw-sharp"。
  task_array.[N].template.video.video_sharp.execution_order
    integer    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  task_array.[N].template.video.video_sharp.amount
    string    锐化的程度， 值越大，锐化越强。
  task_array.[N].template.video.video_contrast.name
    string    对比度算法名称"hw-contrast"。
  task_array.[N].template.video.video_contrast.execution_order
    integer    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  task_array.[N].template.video.video_contrast.contrast
    string    对比度调节的程度， 值越大， 对比度越高。
  task_array.[N].template.video.video_contrast.brightness
    string    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  task_array.[N].template.video.video_superresolution.name
    string    超分算法名称"hw-sr"。
  task_array.[N].template.video.video_superresolution.execution_order
    integer    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  task_array.[N].template.video.video_superresolution.scale
    string    超分倍数，取值范围是[2,8]，默认2。
  task_array.[N].template.video.video_deblock.name
    string    去块算法名称"hw-deblock"。
  task_array.[N].template.video.video_deblock.execution_order
    integer    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  task_array.[N].template.video.video_saturation.name
    string    饱和度算法名称"“hw-saturation"。
  task_array.[N].template.video.video_saturation.execution_order
    integer    1 表示视频处理时第一个执行，2表示第二个执行，以此类推；除不执行，各视频处理算法的执行次序不可相同。
  task_array.[N].template.video.video_saturation.saturation
    string    饱和度调节的程度， 值越大， 饱和度越高。
  task_array.[N].error.code
    string    错误码
  task_array.[N].error.msg
    string    错误信息
  total
    integer    查询结果数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_array": [
    {
      "error": {
        "code": "string",
        "msg": "string"
      },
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
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

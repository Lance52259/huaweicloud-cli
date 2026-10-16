# RunAnimalRecognition

动物识别服务

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/tagging/animal-recognition`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image
    optional    string    body    图像数据，base64编码，要求base64编码最长边最大4000px，支持JPG/PNG/BMP/JPEG格式
  --threshold
    optional    number    body    用户可通过该参数自定义阈值，范围在（0.0~1.0），可不填
```

## 请求示例

```bash
hcloud Image RunAnimalRecognition --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    动物识别结果信息
  result.confidence
    number    置信度，取值范围（0~1）
  result.suggestion
    string    当confidence小于用户指定的阈值时，会返回该字段"suggestion": "uncertainty"；或者用户未指定阈值时，如果suggestion小于默认的阈值，也会返回该字段
  result.tag
    string    标签
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "confidence": 0.8132,
    "suggestion": "uncertainty",
    "tag": "白羽王鸽"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0005",
  "error_msg": "The service does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

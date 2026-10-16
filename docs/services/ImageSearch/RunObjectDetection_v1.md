# RunObjectDetection

目标检测接口。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image/object-detection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    path    检测行业类型，当前仅支持家具行业，取值furniture
  --image
    optional    string    body    图片文件Base64编码字符串。支持JPG/PNG/BMP格式。
  --type
    optional    string    body    检测行业类型，当前仅支持家具行业，取值furniture
```

## 请求示例

```bash
hcloud ImageSearch RunObjectDetection/v1 --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.boxes.[N].x
    integer    左上角x轴坐标
  result.boxes.[N].y
    integer    左上角y轴坐标
  result.boxes.[N].width
    integer    宽度
  result.boxes.[N].height
    integer    高度
  result.boxes.[N].category
    string    类别
  result.boxes.[N].score
    number    置信度，值越接近1表示置信度越高。
  result.image_width
    integer    图片宽度
  result.image_height
    integer    图片高度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "boxes": [
      {
        "category": "sofa",
        "height": 20,
        "score": 0.91,
        "width": 30,
        "x": 10,
        "y": 20
      },
      {
        "category": "desk_lamp",
        "height": 40,
        "score": 0.9,
        "width": 60,
        "x": 50,
        "y": 60
      }
    ],
    "image_height": 600,
    "image_width": 800
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IS.0494",
  "error_msg": "params error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListWatermarkTemplate

查询自定义水印模板。支持指定模板ID查询，或分页全量查询。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/template/watermark`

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
  --page
    optional    integer    query    分页编号。查询指定“task_id”时，该参数无效。
    
    默认值：0。
  --size
    optional    integer    query    每页记录数。取值范围：[1,100]，指定template_id时该参数无效
  --template_id
    optional    array<integer>    query    水印模板ID，最多10个
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC ListWatermarkTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListWatermarkTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC ListWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    水印模板总数。
  templates.[N]
    array<string>    水印模板
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "base": "input",
      "dx": 0.1,
      "dy": 0.1,
      "height": 0.1,
      "image_process": "Original",
      "referpos": "TopRight",
      "template_id": 2743,
      "template_name": "createWatermarkTemplate1xYcdyUz",
      "timeline_duration": "ToEND",
      "timeline_start": 0,
      "type": "Image",
      "width": 0.1
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

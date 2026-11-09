# AddImages

加入图库（批量 + 拉取原图真实校验大小/格式 + 置status=0 + 逐个返回结果）

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/atlases/{{atlas_id}}/images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --atlas_id
    required    string    path    图库ID
  --image_ids.[N]
    required    array<string>    body    需加入的图片ID列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF AddImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF AddImages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_ids": [
      {}
    ]
  },
  "path": {
    "atlas_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF AddImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].image_id
    string    图片ID
  results.[N].success
    boolean    是否加入成功
  results.[N].error_msg
    string    失败原因（如图片id不存在/大小超限/格式不支持）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "error_msg": "string",
      "image_id": "string",
      "success": true
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

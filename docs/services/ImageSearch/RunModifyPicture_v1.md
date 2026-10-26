# RunModifyPicture

修改图像索引库中已存在的图片信息。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/{{instance_name}}/image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_name
    required    string    path    实例名称。
  --path
    required    string    body    图片URL路径，作为图片库中索引图片的ID。
  --tags
    required    object    body    自定义标签，格式为key:value对，其中：
    - 标签名（key值）须存在于实例中；
    - 标签内容（value值）为自定义标签值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ImageSearch RunModifyPicture/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunModifyPicture/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "path": "value",
    "tags": "value"
  },
  "path": {
    "instance_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ImageSearch RunModifyPicture/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    调用成功时表示调用结果。  调用失败时无此字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "Success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IS.0003",
  "error_msg": "Arguments of path can not be null."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

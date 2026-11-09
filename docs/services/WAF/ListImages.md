# ListImages

查询图库图片列表（按status返回缩略图/原图预签名 + status/message）

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/atlases/{{atlas_id}}/images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --atlas_id
    required    string    path    图库ID
  --limit
    optional    integer    query    每页条数，1~1000，默认10
  --name
    optional    string    query    图片名称（模糊匹配）
  --offset
    optional    integer    query    分页偏移量，默认0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListImages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "atlas_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].image_id
    string    图片ID
  items.[N].name
    string    图片名称
  items.[N].url
    string    图片查看的预签名下载地址（GET）
  items.[N].create_time
    integer    图片创建时间（毫秒时间戳）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "create_time": 0,
      "image_id": "string",
      "name": "string",
      "url": "string"
    }
  ],
  "total": 0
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

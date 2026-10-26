# ListPipelineTemplates

流水线模板列表查询

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/pipeline-templates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --region_id
    required    string    query    区域id
  --limit
    optional    integer    query    每页显示的条目数量，默认10
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，默认0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DevStar ListPipelineTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ListPipelineTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "region_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DevStar ListPipelineTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].name
    string    模板名称
  templates.[N].id
    string    模板id
  templates.[N].description
    string    描述信息
  templates.[N].region_id
    string    区域id
  templates.[N].url
    string    预览链接
  count
    integer    模板总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "region_id : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVSTAR.1037",
  "error_msg": "模板不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

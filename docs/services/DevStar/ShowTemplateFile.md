# ShowTemplateFile

该接口可以用于模板作者或模板维护人读取模板文件内容。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/templates/{{template_id}}/files`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型，缺省值为“zh-cn”。
    
    枚举值：
    - zh-cn：中文
    - en-us：英文
  --template_id
    required    string    path    模板ID，通过查询模板列表接口可获取相应的模板ID。
  --file_path
    required    string    query    文件相对路径，基于当前根目录的相对文件路径，例如获取HELP.md文件内容，则文件相对路径为“template-resources/file/HELP.md”。
  --type
    optional    string    query    读取文件来源，缺省值为“source-pachage”。
    
    枚举值：
    - source-package: 源文件压缩包
    - introduction: 说明文件
```

## 请求示例

1. 执行 `hcloud DevStar ShowTemplateFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ShowTemplateFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "template_id": "value"
  },
  "query": {
    "file_path": "value",
    "type": "value"
  }
}
```

```bash
hcloud DevStar ShowTemplateFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  content
    string    文件内容（返回的文件内容为encoding指定的编码格式编码后的内容）。
  encoding
    string    内容编码格式(固定base64)。
  file_name
    string    文件名。
  file_path
    string    文件相对路径。
  file_type
    string    文件类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "cHVibGljIGNsYXNzIFRlc3Qgewp9",
  "encoding": "base64",
  "file_name": "Test.java",
  "file_path": "src/test/java/Test.java",
  "file_type": "text/plain; charset=utf-8"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "file_path : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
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
  "error_code": "DEVSTAR.1039",
  "error_msg": "文件不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

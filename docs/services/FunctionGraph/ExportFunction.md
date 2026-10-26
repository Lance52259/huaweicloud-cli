# ExportFunction

导出函数

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --code
    optional    boolean    query    是否导出函数代码，默认为false。若无type参数，则必填code=true或config=true至少一项。
  --config
    optional    boolean    query    是否导出函数配置，默认为false。若无type参数，则必填code=true或config=true至少一项。
  --type
    optional    string    query    不兼容与code、config参数混用；type=code代表导出代码，type=config代码导出配置
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph ExportFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ExportFunction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "function_urn": "value",
    "project_id": "value"
  },
  "query": {
    "code": true,
    "config": true,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph ExportFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

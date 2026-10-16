# CreateNacosNamespaces

创建nacos命名空间。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/nacos/v1/console/namespaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    required    string    header    企业项目ID
  --x-engine-id
    required    string    header    微服务引擎的实例ID
  --customNamespaceId
    required    string    query    命名空间ID，仅支持大小写字母、数字、短划线（-）和下划线（_），不超过128个字符。
  --namespaceName
    required    string    query    命名空间名，支持非@、#、$、%、^、&、*，不超过128个字符。
  --namespaceDesc
    optional    string    query    命名空间描述，不超过256个字符。
```

## 请求示例

1. 执行 `hcloud CSE CreateNacosNamespaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE CreateNacosNamespaces --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "customNamespaceId": "value",
    "namespaceDesc": "value",
    "namespaceName": "value"
  }
}
```

```bash
hcloud CSE CreateNacosNamespaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

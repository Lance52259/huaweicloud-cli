# ExportFunction

导出函数

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud FunctionGraph ExportFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ExportFunction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud FunctionGraph ExportFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

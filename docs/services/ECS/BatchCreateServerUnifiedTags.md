# BatchCreateServerUnifiedTags

为指定云服务器批量添加标签。

标签管理服务TMS使用该接口批量管理云服务器的标签。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/servers/{{server_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --action
    required    string    body    操作标识（仅支持小写）：create（创建）
  --tags.[N].key
    required    string    body    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 长度不超过36个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].value
    optional    string    body    值。
    
    - 长度不超过43个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    
    - 只能包含数字、字母、中划线“-”、下划线“_”。
```

## 请求示例

1. 执行 `hcloud ECS BatchCreateServerUnifiedTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS BatchCreateServerUnifiedTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS BatchCreateServerUnifiedTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

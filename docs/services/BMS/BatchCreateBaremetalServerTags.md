# BatchCreateBaremetalServerTags

- 为指定裸金属服务器批量添加标签。

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`POST 01 /v1/{{project_id}}/baremetalservers/{{server_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    裸金属服务器ID。
  --action
    required    string    body    操作标识（仅支持小写）：create（创建）。
  --tags.[N].key
    required    string    body    键。
    
    - 最大长度127个unicode字符。
    
    - key不能为空。
  --tags.[N].value
    optional    string    body    值列表。
    
    - 最多20个value。
    
    - value不允许重复。
    
    - 每个值最大长度255个unicode字符。
    
    - 如果values为空则表示any_value。
    
    - value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud BMS BatchCreateBaremetalServerTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS BatchCreateBaremetalServerTags --skeleton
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
hcloud BMS BatchCreateBaremetalServerTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

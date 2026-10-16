# UpdateDocument

修改自定义作业。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/documents/{{document_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --document_id
    required    string    path    -
  --content
    required    string    body    作业内容，DSL语句，最大长度64KB
  --name
    required    string    body    作业名称
  --description
    optional    string    body    描述
  --risk_level
    optional    string    body    风险等级
```

## 请求示例

1. 执行 `hcloud COC UpdateDocument --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateDocument --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value",
    "risk_level": "value"
  },
  "path": {
    "document_id": "value"
  }
}
```

```bash
hcloud COC UpdateDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    编辑作业，系统返回的作业id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "DM20250701180239xxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

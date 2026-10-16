# ListBreifStructTemplate

该接口用于查询结构化模板简略列表。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/lts/struct/customtemplate/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud LTS ListBreifStructTemplate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "create_time": 1632897983441,
      "id": "47629e46-287d-478c-8888-xxxxxxxxxxxx",
      "project_id": "2a473356cca5487f8373be89xxxxxxxx",
      "template_name": "jsonTemplate",
      "template_type": "json"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2017",
  "error_msg": "Find struct template failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

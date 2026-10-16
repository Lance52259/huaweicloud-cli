# ListTemplates

该接口用于查询模板列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/lgsconf/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    string    query    模板类型。custom为自定义模板，system为系统模板。不指定查询模板类型默认查找自定义模板和系统模板。
```

## 请求示例

```bash
hcloud CSS ListTemplates/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  systemTemplates.[N].id
    string    配置文件id。
  systemTemplates.[N].name
    string    配置文件名称。
  systemTemplates.[N].confContent
    string    配置文件内容。
  systemTemplates.[N].desc
    string    描述。
  customTemplates.[N].id
    string    配置文件id。
  customTemplates.[N].name
    string    配置文件名称。
  customTemplates.[N].confContent
    string    配置文件内容。
  customTemplates.[N].desc
    string    描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "customTemplates": [
    {
      "confContent": "xxxxxxxx",
      "desc": "es到安全集群es",
      "id": "2e16fbba-49bf-4690-93af-3f89025c6523",
      "name": "es_to_https_es"
    }
  ],
  "systemTemplates": [
    {
      "confContent": "xxxxxxxx",
      "desc": "logstash config for es",
      "id": "a03b1791-6dc6-453d-961d-88939adc82aa",
      "name": "elasticsearch"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateMetadata2

新增元数据。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/metadatas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    required    string    body    对元数据的描述。
  --is_overwrite
    required    boolean    body    是否覆盖文件。
  --metadata_path
    required    string    body    元数据存储地址。
  --name
    required    string    body    元数据的名字，限制为1-64个字符，且只能包含字母，数字或下划线。
  --ges_metadata.labels.[N].name
    optional    string    body    label名称
  --ges_metadata.labels.[N].properties.[N].{*}
    optional    string    body    属性map
```

## 请求示例

1. 执行 `hcloud GES CreateMetadata2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES CreateMetadata2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "ges_metadata": {
      "labels": [
        {
          "name": "value",
          "properties": [
            {
              "{*}": "value"
            }
          ]
        }
      ]
    },
    "is_overwrite": true,
    "metadata_path": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GES CreateMetadata2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    元数据ID。
  name
    string    元数据名字。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "ff8080815f9a3c84015f9a438ff70001",
  "name": "movie_schema"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.2067",
  "error_msg": "The metadata file already exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# SearchDwByType

获取指定类型下的数据连接信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/atlas/data-warehouses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --dw_type
    required    string    query    数据连接类型。
  --force_refresh
    optional    boolean    query    是否查询最新的。
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    limit
```

## 请求示例

1. 执行 `hcloud DataArtsStudio SearchDwByType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio SearchDwByType --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dw_type": "value",
    "force_refresh": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio SearchDwByType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.[N].dw_name
    string    数据连接名称。
  data.value.[N].dw_id
    string    数据连接ID。
  data.value.[N].display_name
    string    数据连接名称，适配现有实现。
  data.value.[N].dw_type
    string    数据连接类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": [
      {
        "display_name": "string",
        "dw_id": "string",
        "dw_name": "string",
        "dw_type": "string"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

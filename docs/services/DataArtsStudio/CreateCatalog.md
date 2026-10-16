# CreateCatalog

创建流程架构。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/biz/catalogs`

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
  --id
    required    string    body    创建时传空，更新时必填。填写String类型替代Long类型。
  --name
    required    string    body    流程名称。
  --owner
    required    string    body    责任人。
  --bizmetric_num
    optional    integer    body    拥有业务指标数量，前端不传。
  --children_num
    optional    integer    body    拥有子流程的数量，不包括子流程的子流程。
  --create_by
    optional    string    body    创建人。
  --create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --description
    optional    string    body    描述。
  --guid
    optional    string    body    对应资产中ID。
  --next_id
    optional    string    body    下个节点ID，没有则为尾节点。填写String类型替代Long类型。
  --parent_id
    optional    string    body    父目录ID，没有则为根目录。填写String类型替代Long类型。
  --prev_id
    optional    string    body    上个节点ID，没有则为首节点。填写String类型替代Long类型。
  --qualified_id
    optional    string    body    认证ID，自动生成。
  --update_by
    optional    string    body    更新人。
  --update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateCatalog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateCatalog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bizmetric_num": 1,
    "children_num": 1,
    "create_by": "value",
    "create_time": "value",
    "description": "value",
    "guid": "value",
    "id": "value",
    "name": "value",
    "next_id": "value",
    "owner": "value",
    "parent_id": "value",
    "prev_id": "value",
    "qualified_id": "value",
    "update_by": "value",
    "update_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateCatalog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.name
    string    流程名称。
  data.value.description
    string    描述。
  data.value.guid
    string    对应资产中ID。
  data.value.owner
    string    责任人。
  data.value.parent_id
    string    父目录ID，没有则为根目录。填写String类型替代Long类型。
  data.value.prev_id
    string    上个节点ID，没有则为首节点。填写String类型替代Long类型。
  data.value.next_id
    string    下个节点ID，没有则为尾节点。填写String类型替代Long类型。
  data.value.id
    string    创建时传空，更新时必填。填写String类型替代Long类型。
  data.value.qualified_id
    string    认证ID，自动生成。
  data.value.create_by
    string    创建人。
  data.value.update_by
    string    更新人。
  data.value.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.bizmetric_num
    integer    拥有业务指标数量，前端不传。
  data.value.children_num
    integer    拥有子流程的数量，不包括子流程的子流程。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "description": "demo",
      "id": "887366192090767360",
      "name": "demo",
      "owner": "ei_dlg",
      "parent_id": "776737281791897600",
      "prev_id": "885913975320207360"
    }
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
### 错误响应示例（HTTP 404）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# UpdateDesignDataLayers

修改或删除数仓分层

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/design/data-layers`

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
  --levels.[N].description
    optional    string    body    数仓分层描述。
  --levels.[N].disabled_customized_field_ids.[N]
    optional    array<string>    body    该分层禁用的自定义项的ID列表，包括表级自定义项和字段级自定义项。
  --levels.[N].id
    optional    string    body    数仓分层的ID，ID字符串。
  --levels.[N].is_default
    optional    boolean    body    是否是不可删除的默认分层，包含SDI\DWR\DM。
  --levels.[N].level
    optional    integer    body    层级，从1开始。
  --levels.[N].name
    optional    string    body    中文名称。
  --levels.[N].type
    optional    string    body    数仓分层的类型，可以是关系建模（ER）、维度建模（DIMENSION）和数据集市（DM）
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateDesignDataLayers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateDesignDataLayers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "levels": [
      {
        "description": "value",
        "disabled_customized_field_ids": [
          {}
        ],
        "id": "value",
        "is_default": true,
        "level": 1,
        "name": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateDesignDataLayers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.[N].id
    string    数仓分层的ID，ID字符串。
  data.value.[N].level
    integer    层级，从1开始。
  data.value.[N].name
    string    中文名称。
  data.value.[N].type
    string    数仓分层的类型，可以是关系建模（ER）、维度建模（DIMENSION）和数据集市（DM）
  data.value.[N].description
    string    数仓分层描述。
  data.value.[N].is_default
    boolean    是否是不可删除的默认分层，包含SDI\DWR\DM。
  data.value.[N].disabled_customized_field_ids.[N]
    array<string>    该分层禁用的自定义项的ID列表，包括表级自定义项和字段级自定义项。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": [
      {
        "description": "string",
        "disabled_customized_field_ids": [
          "string"
        ],
        "id": "string",
        "is_default": true,
        "level": 0,
        "name": "string",
        "type": "THIRD_NF"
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

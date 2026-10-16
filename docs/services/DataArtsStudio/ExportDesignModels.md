# ExportDesignModels

根据请求参数，导出业务数据，可以导出：码表、数据标准、原子指标、衍生指标、复合指标、汇总表、业务指标、主题、流程、逻辑模型、物理模型、维度、事实表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/export-model`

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
  --asyn
    optional    boolean    body    是否是异步操作导出，true:异步，false:同步。
  --biz_catalog_id
    optional    string    body    所属业务分层的ID，ID字符串。
  --biz_catalog_id_list.[N]
    optional    array<string>    body    所属业务分层的ID，ID字符串。
  --directory_id
    optional    string    body    所属目录ID，ID字符串。
  --ids.[N]
    optional    array<string>    body    导出对象ID的列表，如：某几个逻辑模型的ID，ID字符串。
  --model_id
    optional    string    body    所属关系建模的模型ID，导出关系模型需要此参数，ID字符串。
  --type
    optional    string    body    导出的业务类型：ER(关系建模)，Directory_CodeTable(码表目录)，Directory_Standard(标准目录)，DIM(维度建模)，codeTable(码表);dataStandard 数据标准;directory_id导出指定目录下的码表/数据标准;model_id，biz_catalog_id导出指定模型，目录下的业务表，import_bizcatalog导出流程架构，import_bizmetric导出业务指标。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ExportDesignModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ExportDesignModels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asyn": true,
    "biz_catalog_id": "value",
    "biz_catalog_id_list": [
      {}
    ],
    "directory_id": "value",
    "ids": [
      {}
    ],
    "model_id": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ExportDesignModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.uuid
    string    导入接口返回的唯一标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "uuid": "fd653968-864b-45f6-9842-2b125d2dbfb9"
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

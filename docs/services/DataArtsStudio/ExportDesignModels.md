# ExportDesignModels

根据请求参数，导出业务数据，可以导出：码表、数据标准、原子指标、衍生指标、复合指标、汇总表、业务指标、主题、流程、逻辑模型、物理模型、维度、事实表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/export-model`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ExportDesignModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ExportDesignModels --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asyn": true,
    "biz_catalog_id": "string",
    "biz_catalog_id_list": [
      {}
    ],
    "directory_id": "string",
    "ids": [
      {}
    ],
    "model_id": "string",
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ExportDesignModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

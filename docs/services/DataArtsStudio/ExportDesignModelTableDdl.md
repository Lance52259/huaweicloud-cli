# ExportDesignModelTableDdl

根据模型ID导出指定表的DDL语句。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/workspaces/{{model_id}}/export`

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
  --model_id
    required    string    path    所属关系建模的模型ID，ID字符串。
  --tb_names
    optional    array<string>    query    待导出的表名。
  --with_db
    optional    boolean    query    导出的DDL包不包括数据库名。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ExportDesignModelTableDdl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ExportDesignModelTableDdl --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "model_id": "value",
    "project_id": "value"
  },
  "query": {
    "tb_names": [
      "value1"
    ],
    "with_db": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ExportDesignModelTableDdl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value
    string    接口导出的表的DDL语句。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": "CREATE TABLE IF NOT EXISTS ${database}.class (\n        class_id BIGINT  NOT NULL  comment '1111',\n        class_name VARCHAR(1024)  NOT NULL  comment '2222',\n        teacher VARCHAR(255)  comment '3333'\n,\nPRIMARY KEY(class_id)\n);\nALTER TABLE ${database}.pd_test COMMENT '无';\nCREATE TABLE IF NOT EXISTS ${database}.logic_{}$A_2 (\n        id VARCHAR(255) \n);\nALTER TABLE ${database}.logic_{}$A_2 COMMENT 'aaa';"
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

# ChangeSubjects

修改或删除主题层级。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/subject-levels`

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
  --levels.[N].id
    optional    string    body    编号，ID字符串。
  --levels.[N].level
    optional    integer    body    层级。取值范围为1-7。
  --levels.[N].name_ch
    optional    string    body    中文名称。
  --levels.[N].name_en
    optional    string    body    英文名称。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ChangeSubjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ChangeSubjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "levels": [
      {
        "id": "value",
        "level": 1,
        "name_ch": "value",
        "name_en": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ChangeSubjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.levels.[N].id
    string    编号，ID字符串。
  data.value.levels.[N].level
    integer    层级。取值范围为1-7。
  data.value.levels.[N].name_ch
    string    中文名称。
  data.value.levels.[N].name_en
    string    英文名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "levels": [
        {
          "id": "873154228410097664",
          "level": 1,
          "name_ch": "主题域分组",
          "name_en": "Business Domain Group"
        },
        {
          "id": "873154228414291968",
          "level": 2,
          "name_ch": "主题域",
          "name_en": "Business Domain"
        },
        {
          "id": "873154228414291969",
          "level": 3,
          "name_ch": "业务对象",
          "name_en": "Business Object"
        }
      ]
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

# CreateDirectory

创建目录（数据标准、码表）。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/directorys`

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
  --name
    required    string    body    目录名称。
  --parent_id
    required    string    body    父目录ID，首层传null。填写String类型替代Long类型。
  --prev_id
    required    string    body    上个节点ID，首节点传null。填写String类型替代Long类型。
  --type
    required    string    body    目录类型。
    枚举值：
      - STANDARD_ELEMENT: 数据标准
      - CODE: 码表
  --create_by
    optional    string    body    创建人，只读。
  --create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --description
    optional    string    body    描述。
  --from_public
    optional    boolean    body    是否来自公共层，只读。
  --id
    optional    string    body    ID，创建时可不传，更新时必填。填写String类型替代Long类型。
  --qualified_name
    optional    string    body    目录的资产名称，只读。
  --ref_id
    optional    string    body    关联的主题ID，ID字符串。
  --root_id
    optional    string    body    根节点ID，根节点此ID为自身ID，只读。填写String类型替代Long类型。
  --update_by
    optional    string    body    更新人，只读。
  --update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateDirectory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateDirectory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_by": "string",
    "create_time": "string",
    "description": "string",
    "from_public": true,
    "id": "string",
    "name": "string",
    "parent_id": "string",
    "prev_id": "string",
    "qualified_name": "string",
    "ref_id": "string",
    "root_id": "string",
    "type": "STANDARD_ELEMENT",
    "update_by": "string",
    "update_time": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.name
    string    目录名称。
  data.value.description
    string    描述。
  data.value.type
    string    目录类型。
    枚举值：
      - STANDARD_ELEMENT: 数据标准
      - CODE: 码表
  data.value.id
    string    ID，创建时可不传，更新时必填。填写String类型替代Long类型。
  data.value.parent_id
    string    父目录ID，首层传null。填写String类型替代Long类型。
  data.value.prev_id
    string    上个节点ID，首节点传null。填写String类型替代Long类型。
  data.value.root_id
    string    根节点ID，根节点此ID为自身ID，只读。填写String类型替代Long类型。
  data.value.qualified_name
    string    目录的资产名称，只读。
  data.value.from_public
    boolean    是否来自公共层，只读。
  data.value.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.create_by
    string    创建人，只读。
  data.value.update_by
    string    更新人，只读。
  data.value.ref_id
    string    关联的主题ID，ID字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "id": "1036594387779555328",
      "name": "test",
      "parent_id": "1036594387779552389",
      "prev_id": "1036594387779555328",
      "type": "CODE"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

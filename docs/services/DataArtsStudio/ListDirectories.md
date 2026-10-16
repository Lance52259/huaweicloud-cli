# ListDirectories

获取所有目录(数据标准、码表)。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/directorys`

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
  --type
    required    string    query    获取该目录下的数据，如果有子目录，获取所有子目录的数据。
    枚举值：
      - CODE: 码表目录
      - STANDARD_ELEMENT: 数据标准目录
  --limit
    optional    integer    query    每页查询条数，即查询Y条数据。默认值50，取值范围[1,100]。
  --offset
    optional    integer    query    查询起始坐标，即跳过X条数据，仅支持0或limit的整数倍，不满足则向下取整，默认值0。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListDirectories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDirectories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListDirectories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.[N].name
    string    目录名称。
  data.value.[N].description
    string    描述。
  data.value.[N].type
    string    目录类型。
    枚举值：
      - STANDARD_ELEMENT: 数据标准
      - CODE: 码表
  data.value.[N].id
    string    ID，创建时可不传，更新时必填。填写String类型替代Long类型。
  data.value.[N].parent_id
    string    父目录ID，首层传null。填写String类型替代Long类型。
  data.value.[N].prev_id
    string    上个节点ID，首节点传null。填写String类型替代Long类型。
  data.value.[N].root_id
    string    根节点ID，根节点此ID为自身ID，只读。填写String类型替代Long类型。
  data.value.[N].qualified_name
    string    目录的资产名称，只读。
  data.value.[N].from_public
    boolean    是否来自公共层，只读。
  data.value.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.[N].create_by
    string    创建人，只读。
  data.value.[N].update_by
    string    更新人，只读。
  data.value.[N].ref_id
    string    关联的主题ID，ID字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": [
      {
        "id": "1036594387779555328",
        "name": "test",
        "parent_id": "1036594387779552389",
        "prev_id": "1036594387779555328",
        "type": "CODE"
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

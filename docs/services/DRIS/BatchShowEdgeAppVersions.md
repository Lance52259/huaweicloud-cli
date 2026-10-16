# BatchShowEdgeAppVersions

查询应用版本列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/v2x-edge-apps/{{edge_app_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和连接符（-）的组合，长度36。
  --edge_app_id
    required    string    path    **参数说明**：用户自定义应用唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）、美元符号（$）的组合。
  --limit
    optional    integer    query    **参数说明**：每页记录数。
  --offset
    optional    integer    query    **参数说明**：分页查询时的页码。
  --state
    optional    string    query    **参数说明**：应用版本状态。
    
    **取值范围**：
    
    - DRAFT：草稿
    
    - PUBLISHED：发布
    
    - OFF_SHELF：下线
  --version
    optional    string    query    **参数说明**：应用版本搜索关键字。
```

## 请求示例

1. 执行 `hcloud DRIS BatchShowEdgeAppVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS BatchShowEdgeAppVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "edge_app_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "state": "value",
    "version": "value"
  }
}
```

```bash
hcloud DRIS BatchShowEdgeAppVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：总记录数。
  versions.[N].edge_app_id
    string    **参数说明**：用户自定义应用唯一ID。
  versions.[N].version
    string    **参数说明**：应用版本。
  versions.[N].description
    string    **参数说明**：应用描述。
    
    **取值范围**：只允许中文、字母、数字、下划线（_）、中文分号（；）、中文冒号（：）、中文问号（？）、中文感叹号（！）中文逗号（，）、中文句号（。）、英文引号（;）、英文冒号（:）、英文逗号（,）、英文句号（.）、英文问号（?）、英文感叹号（!）、顿号（、）、连接符（-）的组合。
  versions.[N].created_time
    string    **参数说明**：创建时间。
  versions.[N].last_modified_time
    string    **参数说明**：最后一次修改时间。
  versions.[N].state
    string    **参数说明**：应用版本状态。
    
    **取值范围**：
    
    - DRAFT：草稿
    
    - PUBLISHED：发布
    
    - OFF_SHELF：下线
  versions.[N].publish_time
    string    **参数说明**：发布时间。
  versions.[N].off_shelf_time
    string    **参数说明**：下线时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "versions": [
    {
      "created_time": "2021-12-23T12:42:50",
      "description": "hello",
      "edge_app_id": "17442350272644024878411165216381",
      "last_modified_time": "2021-12-23T12:42:50",
      "state": "DRAFT",
      "version": "2.0.1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

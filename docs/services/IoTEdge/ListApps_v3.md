# ListApps

应用服务器可调用此接口查询应用模板列表。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    query    应用ID
  --app_type
    optional    string    query    应用类型
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000。
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0。
  --provider_type
    optional    string    query    应用来源
```

## 请求示例

1. 执行 `hcloud IoTEdge ListApps/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge ListApps/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_type": "value",
    "limit": 1,
    "offset": 1,
    "provider_type": "value"
  }
}
```

```bash
hcloud IoTEdge ListApps/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数
  page_info.offset
    integer    页码
  page_info.limit
    integer    每页记录数
  apps.[N].app_id
    string    应用模板ID
  apps.[N].description
    string    应用描述
  apps.[N].app_type
    string    应用类型
  apps.[N].provider_type
    string    应用来源
  apps.[N].create_time
    string    创建时间
  apps.[N].update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_id": "string",
      "app_type": "string",
      "create_time": "string",
      "description": "string",
      "provider_type": "string",
      "update_time": "string"
    }
  ],
  "count": 1000000,
  "page_info": {
    "limit": 1000,
    "offset": 1000000
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

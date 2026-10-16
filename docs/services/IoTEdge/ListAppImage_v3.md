# ListAppImage

应用服务器可调用此接口查询应用版本包含的镜像列表。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/apps/{{app_id}}/versions/{{version}}/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --version
    required    string    path    应用版本
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000。
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0。
```

## 请求示例

1. 执行 `hcloud IoTEdge ListAppImage/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge ListAppImage/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value",
    "version": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IoTEdge ListAppImage/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  app_images.[N].image_namespace
    string    镜像组织
  app_images.[N].name
    string    镜像仓库名称
  app_images.[N].tag
    string    镜像tag
  app_images.[N].digest
    string    镜像摘要
  app_images.[N].create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_images": [
    {
      "create_time": "string",
      "digest": "sha256:38f3f34301cec3cabd9de3f65f2b313ed7e44d6b211254e7156d12229c5b459f",
      "image_namespace": "iot",
      "name": "edge_manager",
      "tag": "1.0.0"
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

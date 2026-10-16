# BatchListEdgeAppVersions

查询应用版本列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-apps/{{edge_app_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_app_id
    required    string    path    应用版本,应用内版本唯一。
  --ai_card_type
    optional    string    query    ai加速卡类型
  --arch
    optional    string    query    支持架构
  --deploy_type
    optional    string    query    应用部署类型
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --state
    optional    string    query    应用版本状态
  --version
    optional    string    query    应用版本搜索关键字
```

## 请求示例

1. 执行 `hcloud IoTEdge BatchListEdgeAppVersions/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge BatchListEdgeAppVersions/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "edge_app_id": "value",
    "project_id": "value"
  },
  "query": {
    "ai_card_type": "value",
    "arch": "value",
    "deploy_type": "value",
    "limit": 1,
    "offset": 1,
    "state": "value",
    "version": "value"
  }
}
```

```bash
hcloud IoTEdge BatchListEdgeAppVersions/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  versions.[N].edge_app_id
    string    应用ID
  versions.[N].name
    string    应用名称
  versions.[N].version
    string    应用名称
  versions.[N].sdk_version
    string    应用集成的边缘SDK版本
  versions.[N].description
    string    应用描述
  versions.[N].deploy_type
    string    部署类型docker|process
  versions.[N].deploy_multi_instance
    boolean    是否允许部署多实例
  versions.[N].create_time
    string    创建时间
  versions.[N].update_time
    string    最后一次修改时间
  versions.[N].state
    string    应用版本状态
  versions.[N].arch.[N]
    array<string>    架构
  versions.[N].publish_time
    string    发布时间
  versions.[N].off_shelf_time
    string    下线时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "page_info": {
    "limit": 0,
    "offset": 0
  },
  "versions": [
    {
      "arch": [
        null
      ],
      "create_time": "2020-05-28T11:31:29.740Z",
      "deploy_type": "string",
      "description": "this is a test app",
      "edge_app_id": "test-app",
      "off_shelf_time": "2020-05-28T11:31:29.740Z",
      "publish_time": "2020-05-28T11:31:29.740Z",
      "state": "PUBLISHED",
      "update_time": "2020-05-28T11:31:29.740Z",
      "version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowLtsConfigs

查询实例LTS日志配置列表

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/logs/lts-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --instance_id
    optional    string    query    实例ID。
  --instance_name
    optional    string    query    实例名称
  --limit
    optional    string    query    查询记录数，默认值为10，最小为1，最大为100。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowLtsConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowLtsConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud GaussDB ShowLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    日志类型。
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    日志组ID。
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    日志流ID。
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    是否开启
  instance_lts_configs.[N].instance.id
    string    实例ID。
  instance_lts_configs.[N].instance.name
    string    实例名称。
  instance_lts_configs.[N].instance.mode
    string    实例类型。
  instance_lts_configs.[N].instance.engine_name
    string    引擎名称。
  instance_lts_configs.[N].instance.engine_version
    string    引擎版本。
  instance_lts_configs.[N].instance.status
    string    状态。
  instance_lts_configs.[N].instance.enterprise_project_id
    string    企业项目ID。
  instance_lts_configs.[N].instance.enterprise_project_name
    string    企业项目名称。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "engine_name": "gaussdb-mysql",
        "engine_version": 2,
        "enterprise_project_id": 0,
        "enterprise_project_name": "eps",
        "id": "61a4ea66210545909d74a05c27a7179ein07",
        "mode": "ha",
        "name": "gaussdb-mysql-instance01",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "error_log",
          "lts_group_id": "c3dd5233-24a1-443c-6b40-310b3ad85382",
          "lts_stream_id": "9b476e31-b745-4e76-8d78-2081168651f7"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

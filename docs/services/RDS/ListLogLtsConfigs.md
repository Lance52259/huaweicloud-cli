# ListLogLtsConfigs

获取LTS配置信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/{{engine}}/instances/logs/lts-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --engine
    required    string    path    引擎，暂只支持mysql。
  --enterprise_project_id
    optional    string    query    企业项目ID。默认为空。
  --instance_id
    optional    string    query    实例ID。默认为空。
  --instance_name
    optional    string    query    实例名称。默认为空。
  --instance_status
    optional    string    query    实例状态
  --limit
    optional    integer    query    查询记录数。默认10。
  --offset
    optional    integer    query    索引位置，偏移量。默认0。
  --sort
    optional    string    query    排序
```

## 请求示例

1. 执行 `hcloud RDS ListLogLtsConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListLogLtsConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "instance_status": "value",
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud RDS ListLogLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_lts_configs
    array    实例的LTS配置
  instance_lts_configs.instance
    string    实例信息
  instance_lts_configs.instance.actions
    array    实例进行中的任务
  instance_lts_configs.instance.engine_category
    string    引擎分类
  instance_lts_configs.instance.engine_name
    string    引擎名
  instance_lts_configs.instance.engine_version
    string    引擎版本
  instance_lts_configs.instance.enterprise_project_id
    string    企业项目id
  instance_lts_configs.instance.id
    string    实例id
  instance_lts_configs.instance.name
    string    实例名称
  instance_lts_configs.instance.status
    string    实例状态
  instance_lts_configs.lts_configs
    array    LTS配置信息
  instance_lts_configs.lts_configs.enabled
    boolean    是否开启上传至lts
  instance_lts_configs.lts_configs.log_type
    string    日志类型
  instance_lts_configs.lts_configs.lts_group_id
    string    日志组id
  instance_lts_configs.lts_configs.lts_stream_id
    string    日志流id
  total_count
    integer    结果集大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [
          "string"
        ],
        "engine_category": "string",
        "engine_name": "string",
        "engine_version": "string",
        "enterprise_project_id": "string",
        "id": "string",
        "name": "string",
        "status": "string"
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "string",
          "lts_group_id": "string",
          "lts_stream_id": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

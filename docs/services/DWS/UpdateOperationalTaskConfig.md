# UpdateOperationalTaskConfig

修改调度运维任务公共配置。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks/configuration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --parallel_max
    optional    integer    body    **参数解释**：
    用户表VacuumFull运维任务最大并发数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~24
    **默认取值**：
    不涉及。
  --parallel_min
    optional    integer    body    **参数解释**：
    用户表VacuumFull运维任务最小并发数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~24
    **默认取值**：
    不涉及。
  --small_cu_percentage
    optional    number    body    **参数解释**：
    小CU占比。
    **约束限制**：
    不涉及。
    **取值范围**：
    0.01~99.99。
    **默认取值**：
    不涉及。
  --small_cu_rows_limit
    optional    integer    body    **参数解释**：
    小CU阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~1000。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS UpdateOperationalTaskConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateOperationalTaskConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "parallel_max": 1,
    "parallel_min": 1,
    "small_cu_percentage": 1,
    "small_cu_rows_limit": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateOperationalTaskConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    **参数解释**：
    请求成功时的空白响应。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

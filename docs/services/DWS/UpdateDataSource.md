# UpdateDataSource

该接口用于更新一个数据源。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/ext-data-sources/{{ext_data_source_id}}`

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
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --ext_data_source_id
    required    string    path    **参数解释**：
    数据源ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --reconfigure.agency
    optional    string    body    **参数解释**：
    委托。
    **取值范围**：
    不涉及。
  --reconfigure.reboot
    optional    boolean    body    **参数解释**：
    重启。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS UpdateDataSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateDataSource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "reconfigure": {
      "agency": "value",
      "reboot": true
    }
  },
  "path": {
    "cluster_id": "value",
    "ext_data_source_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateDataSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    更新数据源任务ID。
    **取值范围**：
    不涉及。
  data_source_id
    string    **参数解释**：
    数据源ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_source_id": "d303f19c-fbd1-4716-ae04-07d1ff358f22",
  "job_id": "2c9081c88418ed420184197c8bc80001"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

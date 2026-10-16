# ShowHtapLtsConfig

查询实例LTS日志配置列表

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/starrocks/instances/logs/lts-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业project ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    不涉及。
  --instance_id
    optional    string    query    **参数解释**：
    
    HTAP标准版实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --instance_name
    optional    string    query    **参数解释**：
    HTAP标准版实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    查询记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    0-100。
    
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：   
    
    0-10000。
    
    **默认取值**：
    
    0。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowHtapLtsConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowHtapLtsConfig --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ShowHtapLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    **参数解释**：
    日志类型。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    **参数解释**：
    LTS日志组ID。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    **参数解释**：
    LTS日志流ID。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    **参数解释**：
    LTS配置开关状态。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].instance.id
    string    **参数解释**：
    HTAP标准版实例ID，此参数是实例的唯一标识。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，长度为36个字符。
  instance_lts_configs.[N].instance.name
    string    **参数解释**：
    HTAP标准版实例名称。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].instance.mode
    string    **参数解释**：
    
    HTAP标准版实例模式。
    
    **取值范围**：
    
    - Cluster：集群模式。
    - Single：单机模式。
  instance_lts_configs.[N].instance.engine_name
    string    **参数解释**：
    引擎类型。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].instance.engine_version
    string    **参数解释**：
    引擎版本。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].instance.status
    string    **参数解释**：
    HTAP标准版实例状态。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].instance.enterprise_project_id
    string    **参数解释**：
    企业project ID。
    
    **取值范围**：
    
    不涉及。
  instance_lts_configs.[N].instance.enterprise_project_name
    string    **参数解释**：
    企业project名称。
    
    **取值范围**：
    
    不涉及。
  total_count
    integer    **参数解释**：
    实例数。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "engine_name": "starrocks",
        "engine_version": "2.0.48",
        "enterprise_project_id": "0",
        "enterprise_project_name": "string",
        "id": "4c2614fe03ae4ec28184a277b8c00c03in17",
        "mode": "Cluster",
        "name": "gauss-HTAP",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": false,
          "log_type": "error_log",
          "lts_group_id": "460d8437-9dcb-47d0-8c56-5758f2042272",
          "lts_stream_id": "bad1ca5d-e347-437f-be89-f2e08ce117b8"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
